"use client";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import Checkbox from "@mui/material/Checkbox";
import FormControl from "@mui/material/FormControl";
import FormControlLabel from "@mui/material/FormControlLabel";
import FormLabel from "@mui/material/FormLabel";
import Link from "@mui/material/Link";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";
import { useRouter } from "next/navigation";
import * as React from "react";
import { useInitialFormState, useRedirectTo } from "../../../Client";
import { passkeyLogin } from "@/libs/security";
import { submitSignIn } from "../../actions/signIn";
import { SitemarkIcon } from "../../CustomIcons";
import ForgotPassword from "../../ForgotPassword";
import { Card } from "../Base";

const passkeyLoginAvailable = true;

function safeRedirect(target: string | undefined): string {
  if (!target) return "/dashboard";
  try {
    const url = new URL(target, window.location.origin);
    return url.origin === window.location.origin && /^https?:$/.test(url.protocol)
      ? `${url.pathname}${url.search}${url.hash}`
      : "/dashboard";
  } catch { return "/dashboard"; }
}

export default function SignUpCard() {
  const initialState = useInitialFormState();
  const redirectTo = useRedirectTo();

  const [passwordError, setPasswordError] = React.useState(false);
  const [passwordErrorMessage, setPasswordErrorMessage] = React.useState("");

  const [forgotPasswordOpen, setForgotPasswordOpen] = React.useState(false);

  const [inProgress, setInProgress] = React.useState(false);
  const passkeyOnly = false; // Never look up an account's policy before authentication.
  const [webAuthnSupported, setWebAuthnSupported] = React.useState(false);
  const [backupCode, setBackupCode] = React.useState("");
  const [signInMethod, setSignInMethod] = React.useState<
    "password" | "passkey" | "backup-code"
  >("password");

  React.useEffect(() => {
    setWebAuthnSupported(typeof PublicKeyCredential!=="undefined" && !!PublicKeyCredential.parseRequestOptionsFromJSON);
  }, []);

  const getUsername = () =>
    (document.getElementById("username") as HTMLInputElement | null)?.value.trim() || "";

  const signInWithPasskey = async () => {
    setInProgress(true);
    try {
      await passkeyLogin();
      window.location.assign(safeRedirect(redirectTo));
    } catch {
      setPasswordError(true);
      setPasswordErrorMessage("カスタムIDまたは認証情報が正しくありません。");
    } finally {
      setInProgress(false);
    }
  };

  const signInWithBackupCode = async () => {
    setInProgress(true);
    try {
      const username = getUsername();
      if (!username || !backupCode.trim()) throw new Error("invalid_credentials");
      const response = await fetch("/api/auth/recovery", {
        method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ username, code: backupCode }),
      });
      if (!response.ok) throw new Error("invalid_credentials");
      window.location.assign(safeRedirect(redirectTo));
    } catch {
      setPasswordError(true);
      setPasswordErrorMessage("カスタムIDまたは認証情報が正しくありません。");
    } finally {
      setInProgress(false);
      setBackupCode("");
    }
  };

  const handleClickOpen = () => {
    setForgotPasswordOpen(true);
  };

  const handleClose = () => {
    setForgotPasswordOpen(false);
  };

  const validateInputs = () => {
    setInProgress(true);
    const password = document.getElementById("password") as HTMLInputElement;

    let isValid = true;

    if (!password.value) {
      setPasswordError(true);
      setPasswordErrorMessage("パスワードを入力してください。");
      isValid = false;
    } else {
      setPasswordError(false);
      setPasswordErrorMessage("");
    }

    if (!isValid) setInProgress(false);

    return isValid;
  };

  const router = useRouter();

  return (
    <Card variant="outlined">
      <Box sx={{ display: { xs: "flex", md: "none" } }}>
        <SitemarkIcon />
      </Box>
      <Typography
        component="h1"
        variant="h4"
        sx={{ width: "100%", fontSize: "clamp(2rem, 10vw, 2.15rem)" }}
      >
        サインイン
      </Typography>
      <Typography sx={{ textAlign: "left" }}>
        メンバーではありませんか？{" "}
        <span>
          <Link href="/signup" variant="body2" sx={{ alignSelf: "center" }}>
            サインアップ
          </Link>
        </span>
      </Typography>
      <Typography sx={{ textAlign: "left" }}>
        既存メンバーですか？{" "}
        <span>
          <Link href="/migrate" variant="body2" sx={{ alignSelf: "center" }}>
            アカウント移行
          </Link>
        </span>
      </Typography>
      <Box
        component="form"
        noValidate
        sx={{ display: "flex", flexDirection: "column", width: "100%", gap: 2 }}
        action={async (data: FormData) => {
          setInProgress(true);
          const result = await submitSignIn(data);
          if (result.redirectTo) {
            router.push(result.redirectTo);
          }
          setInProgress(false);
        }}
      >
        <input
          type="hidden"
          name="redirectTo"
          value={redirectTo ? redirectTo : "/dashboard"}
        />
        {signInMethod!=="passkey" && <FormControl>
          <FormLabel htmlFor="username">カスタムID</FormLabel>
          <TextField
            id="username"
            type="text"
            name="username"
            placeholder="your_username"
            defaultValue={initialState?.username}
            autoComplete="username"
            autoFocus
            required
            fullWidth
            variant="outlined"
            color={"primary"}
          />
          {signInMethod !== "password" && (
            <Typography variant="caption" color="text.secondary" sx={{ mt: 0.75 }}>
              このカスタムIDに発行されたバックアップコードを使用します。
            </Typography>
          )}
        </FormControl>}
        {signInMethod === "password" && !passkeyOnly && <FormControl>
          <Box sx={{ display: "flex", justifyContent: "space-between" }}>
            <FormLabel htmlFor="password">パスワード</FormLabel>
            <Link
              component="button"
              type="button"
              onClick={handleClickOpen}
              variant="body2"
              disabled={inProgress}
              sx={{ alignSelf: "baseline" }}
            >
              パスワードをお忘れですか？
            </Link>
          </Box>
          <TextField
            error={passwordError}
            helperText={passwordErrorMessage}
            name="password"
            placeholder="••••••"
            type="password"
            id="password"
            autoComplete="current-password"
            autoFocus
            required
            fullWidth
            variant="outlined"
            color={passwordError ? "error" : "primary"}
          />
        </FormControl>}
        {signInMethod === "password" && !passkeyOnly && <FormControlLabel
          control={<Checkbox value="remember" color="primary" />}
          label={"ログイン状態を保持する"}
        />}
        {signInMethod === "password" && !passkeyOnly && <Button
          type="submit"
          fullWidth
          variant="contained"
          onSubmit={validateInputs}
          color={"primary"}
          disabled={inProgress}
        >
          {!inProgress ? "サインイン" : "サインイン中..."}
        </Button>}
        {passwordError && (
          <Typography color="error" variant="body2">
            {passwordErrorMessage}
          </Typography>
        )}
        {signInMethod === "passkey" && <Button
          type="button"
          fullWidth
          variant="contained"
          onClick={() => void signInWithPasskey()}
          disabled={inProgress || !webAuthnSupported}
        >
          {inProgress ? "認証中..." : "パスキーでログイン"}
        </Button>}
        {signInMethod === "backup-code" && <>
          <TextField
            autoFocus
            fullWidth
            label="バックアップコード"
            value={backupCode}
            onChange={(event) => setBackupCode(event.target.value)}
            autoComplete="one-time-code"
            placeholder="ABCD1234-EFAB5678"
          />
          <Button
            type="button"
            fullWidth
            variant="contained"
            onClick={() => void signInWithBackupCode()}
            disabled={inProgress || !backupCode.trim()}
          >
            {inProgress ? "認証中..." : "バックアップコードでログイン"}
          </Button>
        </>}
        {signInMethod === "password" && !passkeyOnly && <>
          {passkeyLoginAvailable && <Button
            type="button"
            fullWidth
            variant="outlined"
            onClick={() => setSignInMethod("passkey")}
            disabled={inProgress || !webAuthnSupported}
          >
            パスキーでログイン
          </Button>}
          <Button
            type="button"
            fullWidth
            variant="text"
            disabled={inProgress}
            onClick={() => setSignInMethod("backup-code")}
          >
            バックアップコードを使用
          </Button>
        </>}
        {signInMethod !== "password" && (
          <Button
            type="button"
            fullWidth
            variant="text"
            disabled={inProgress}
            onClick={() => {
              setSignInMethod("password");
              setBackupCode("");
              setPasswordError(false);
              setPasswordErrorMessage("");
            }}
          >
            別の方法でログイン
          </Button>
        )}
        {passkeyOnly && signInMethod === "password" && <>
          {passkeyLoginAvailable && <Button
            type="button"
            fullWidth
            variant="contained"
            onClick={() => setSignInMethod("passkey")}
            disabled={inProgress || !webAuthnSupported}
          >
            パスキーでログイン
          </Button>}
          <Button
            type="button"
            fullWidth
            variant="text"
            disabled={inProgress}
            onClick={() => setSignInMethod("backup-code")}
          >
            バックアップコードを使用
          </Button>
        </>}
      </Box>
      <ForgotPassword open={forgotPasswordOpen} handleClose={handleClose} />
    </Card>
  );
}

function base64UrlDecode(value: string): ArrayBuffer {
  const binary = atob(value.replace(/-/g, "+").replace(/_/g, "/"));
  return Uint8Array.from(binary, (char) => char.charCodeAt(0)).buffer;
}

function base64UrlEncode(buffer: ArrayBuffer): string {
  return btoa(String.fromCharCode(...new Uint8Array(buffer)))
    .replace(/\+/g, "-")
    .replace(/\//g, "_")
    .replace(/=+$/, "");
}
