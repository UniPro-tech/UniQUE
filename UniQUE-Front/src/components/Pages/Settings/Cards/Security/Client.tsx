"use client";
import {
  Accordion,
  AccordionDetails,
  AccordionSummary,
  Card,
  Chip,
  Divider,
  Stack,
  Typography,
} from "@mui/material";
import ExpandMoreIcon from "@mui/icons-material/ExpandMore";
import React from "react";
import type { SessionData } from "@/classes/Session";
import type { UserData } from "@/classes/types/User";
import ForgotPassword from "@/components/Dialogs/ForgotPassword";
import BackupCodesSection from "./BackupCodes";
import PasswordSection from "./Password";
import SessionsSection from "./Sessions";
import TOTPSection from "./TOTP";
import WebAuthnSection from "./WebAuthn";

export default function SecuritySettingsCardClient({
  user,
  currentSessionId,
  sessions,
}: {
  user: UserData;
  currentSessionId: string;
  sessions: SessionData[];
}) {
  const [open, setOpen] = React.useState(false);
  const handleClickOpen = () => setOpen(true);
  const handleClose = () => setOpen(false);

  const [totpEnabled, setTotpEnabled] = React.useState(user.isTotpEnabled === true);
  const totpStatus = totpEnabled ? "有効" : "無効";
  const sessionCount = sessions.length;

  return (
    <>
      <Card
        variant="outlined"
        sx={{ display: "flex", p: 2, flexDirection: "column", gap: 2 }}
      >
        <Stack spacing={2}>
          <Stack>
            <Typography variant="h5" component={"h3"}>
              セキュリティ設定
            </Typography>
            <Typography variant="body2">
              パスワード、二段階認証、セッション管理をまとめて確認できます。
            </Typography>
          </Stack>

          <Stack
            direction={{ xs: "column", sm: "row" }}
            spacing={1}
            sx={{
              alignItems: { xs: "flex-start", sm: "center" },
              flexWrap: "wrap",
            }}
          >
            <Chip
              label={`TOTP: ${totpStatus}`}
              color={totpEnabled ? "success" : "default"}
              size="small"
            />
            <Chip
              label={`ログイン中の端末: ${sessionCount}件`}
              variant="outlined"
              size="small"
            />
            <Chip label="パスワード保護中" variant="outlined" size="small" />
          </Stack>
        </Stack>

        <Divider />

        <SecurityGroup
          title="ログイン方法"
          description="ログインに使う認証方法を管理します。"
          defaultExpanded
        >
          <PasswordSection user={user} handleClickOpen={handleClickOpen} />
          <TOTPSection user={user} enabled={totpEnabled} onEnabledChange={setTotpEnabled} />
          <WebAuthnSection user={user} totpEnabled={totpEnabled} />
        </SecurityGroup>
        <SecurityGroup
          title="復旧方法"
          description="パスキーを使えない場合に備え、バックアップコードを安全に保管してください。"
        >
          <BackupCodesSection user={user} />
        </SecurityGroup>
        <SecurityGroup
          title="端末とセッション"
          description="ログイン中の端末を確認し、不要なセッションを終了できます。"
        >
          <SessionsSection
            currentSessionId={currentSessionId}
            sessions={sessions}
          />
        </SecurityGroup>
      </Card>
      <ForgotPassword open={open} handleClose={handleClose} />
    </>
  );
}

function SecurityGroup({
  title,
  description,
  children,
  defaultExpanded = false,
}: React.PropsWithChildren<{
  title: string;
  description: string;
  defaultExpanded?: boolean;
}>) {
  return (
    <Accordion
      defaultExpanded={defaultExpanded}
      disableGutters
      sx={{ border: 1, borderColor: "divider", borderRadius: "8px !important", overflow: "hidden", "&:before": { display: "none" } }}
    >
      <AccordionSummary expandIcon={<ExpandMoreIcon />} sx={{ px: { xs: 2, sm: 3 }, py: 0.5 }}>
        <Stack spacing={0.5} sx={{ pr: 2 }}>
          <Typography component="h4" variant="h6">{title}</Typography>
          <Typography variant="body2" color="text.secondary">{description}</Typography>
        </Stack>
      </AccordionSummary>
      <AccordionDetails sx={{ px: { xs: 2, sm: 3 }, pb: 3, pt: 1 }}>
        <Stack spacing={3}>{children}</Stack>
      </AccordionDetails>
    </Accordion>
  );
}
