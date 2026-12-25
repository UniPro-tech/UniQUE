import { cookies } from "next/headers";
import { RedirectType, redirect } from "next/navigation";
import { Application } from "@/classes/Application";
import { Session } from "@/classes/Session";
import ConsentCard from "@/components/Pages/Authorization/ConsentCard";
import TemporarySnackProvider, {
  type SnackbarData,
} from "@/components/TemporarySnackProvider";
import { createApiClient } from "@/libs/apiClient";

export default async function Page({
  searchParams,
}: {
  searchParams: Promise<{
    auth_request_id?: string;
    error?: string;
  }>;
}) {
  const params = await searchParams;
  const { auth_request_id, error } = params;

  if (error) {
    return (
      <main style={{ padding: 24 }}>
        <h1>Authorization Error</h1>
        <p>
          {error === "forbidden_scope"
            ? "このスコープに対する認可を行う権限がありません。"
            : error}
        </p>
      </main>
    );
  }

  if (!auth_request_id) {
    return (
      <main style={{ padding: 24 }}>
        <h1>Bad Request</h1>
        <p>不正なリクエストです。</p>
      </main>
    );
  }

  // auth_request_idから認可リクエスト情報を取得
  const apiClientForAuthReq = createApiClient(process.env.AUTH_API_URL);
  const authReqRes = await apiClientForAuthReq.get(
    `/internal/auth-requests/${encodeURIComponent(auth_request_id)}`,
  );
  const snacks: SnackbarData[] = [];
  if (!authReqRes.ok) {
    snacks.push({
      message: "不正なリクエストです。AuthRequestの取得に失敗しました。",
      variant: "error",
    });
    return (
      <>
        <TemporarySnackProvider snacks={snacks} />
        <main style={{ padding: 24 }}>
          <h1>Bad Request</h1>
          <p>不正なリクエストです。</p>
        </main>
      </>
    );
  }
  const authReqData = (await authReqRes.json()) as AuthorizationResponse;
  const requestQuery = new URLSearchParams({ auth_request_id });
  const signInUrl = `/signin?redirect=${encodeURIComponent(`/authorization?${requestQuery}`)}`;
  const session = await Session.getCurrent();
  if (!session) {
    if (authReqData.prompt === "none") {
      redirectAuthorizationError(authReqData, "login_required");
    }
    redirect(signInUrl, RedirectType.replace);
  }
  const sessionJson = session.toJson();

  const cookieStore = await cookies();
  const COOKIE_NAME = "session_jwt";
  const jwtToken = cookieStore.get(COOKIE_NAME)?.value;
  if (!jwtToken) {
    redirect(signInUrl, RedirectType.replace);
  }

  // Server-side API calls must use the Docker-internal URL. Browser redirects
  // and form actions use the public URL instead.
  const authApiUrl =
    process.env.AUTH_API_URL || process.env.NEXT_PUBLIC_AUTH_API_URL;
  const publicAuthApiUrl = process.env.NEXT_PUBLIC_AUTH_API_URL || authApiUrl;
  const authClient = createApiClient(authApiUrl);
  // Auth is authoritative for reuse.  Keep this conservative pre-check while
  // old and new Auth replicas can coexist during a rolling deployment: older
  // Auth accepted this endpoint without checking the saved scopes.
  const consentResponse = await authClient.get(
    `/internal/consents?${new URLSearchParams({ user_id: sessionJson.userId, application_id: authReqData.client_id })}`,
  );
  const requestedScopes = new Set(
    authReqData.scope.split(/\s+/).filter(Boolean),
  );
  let hasSavedConsent = false;
  if (consentResponse.ok) {
    const data = await consentResponse.json();
    const consents: { application_id?: string; scope?: string }[] =
      Array.isArray(data) ? data : (data.data ?? []);
    hasSavedConsent = consents.some(
      (consent) =>
        consent.application_id === authReqData.client_id &&
        [...requestedScopes].every((scope) =>
          new Set(consent.scope?.split(/\s+/).filter(Boolean)).has(scope),
        ),
    );
  }
  const mayReuse = hasSavedConsent && authReqData.prompt !== "consent";
  if (mayReuse) {
    const reuse = await authClient.post(
      `/internal/auth-requests/${encodeURIComponent(auth_request_id)}/consented`,
    );
    if (reuse.ok) {
      const query = new URLSearchParams({ authorization_id: auth_request_id });
      redirect(`${publicAuthApiUrl}/consented?${query}`, RedirectType.replace);
    }
    if (reuse.status === 401) {
      if (authReqData.prompt === "none")
        redirectAuthorizationError(authReqData, "login_required");
      redirect(signInUrl, RedirectType.replace);
    }
    if (reuse.status === 403) {
      if (authReqData.prompt === "none")
        redirectAuthorizationError(authReqData, "access_denied");
      redirect("/authorization?error=forbidden_scope", RedirectType.replace);
    }
    if (reuse.status === 400)
      redirect("/authorization?error=invalid_request", RedirectType.replace);
    if (reuse.status !== 409)
      redirectAuthorizationError(authReqData, "server_error");
  }
  if (authReqData.prompt === "none")
    redirectAuthorizationError(authReqData, "consent_required");

  const app = await Application.getById(authReqData.client_id);
  if (!app) {
    snacks.push({ message: "不正なクライアントIDです。", variant: "error" });
    return (
      <>
        <TemporarySnackProvider snacks={snacks} />
        <main style={{ padding: 24 }}>
          <h1>Bad Request</h1>
          <p>不正なクライアントIDです。</p>
        </main>
      </>
    );
  }

  return (
    <>
      <TemporarySnackProvider snacks={snacks} />
      <ConsentCard
        app={await app.toJson()}
        user={(await session.getUser()).toJson()}
        scope={authReqData.scope}
        jwt={jwtToken}
        redirect_uri={authReqData.redirect_uri}
        state={authReqData.state}
        auth_request_id={auth_request_id}
        action={`${publicAuthApiUrl}/authorization`}
      />
    </>
  );
}

function redirectAuthorizationError(
  request: AuthorizationResponse,
  error: string,
): never {
  const redirectUrl = new URL(request.redirect_uri);
  redirectUrl.searchParams.set("error", error);
  if (request.state) {
    redirectUrl.searchParams.set("state", request.state);
  }
  redirect(redirectUrl.toString(), RedirectType.replace);
}

interface AuthorizationResponse {
  client_id: string;
  redirect_uri: string;
  scope: string;
  state?: string;
  response_type?: string;
  prompt?: string;
  nonce?: string;
  code_challenge?: string;
  code_challenge_method?: string;
}
