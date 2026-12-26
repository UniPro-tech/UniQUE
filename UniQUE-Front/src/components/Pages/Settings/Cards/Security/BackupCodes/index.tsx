"use client";

import {
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Divider,
  Stack,
  Typography,
} from "@mui/material";
import { enqueueSnackbar } from "notistack";
import { useCallback, useEffect, useRef, useState } from "react";
import type { UserData } from "@/classes/types/User";
import { securityRequest, stepUp } from "@/libs/security";

export default function BackupCodesSection({ user }: { user: UserData }) {
  const [remaining, setRemaining] = useState<number | null>(null);
  const [codes, setCodes] = useState<string[] | null>(null);
  const [regenerating, setRegenerating] = useState(false);
  const [loaded, setLoaded] = useState(false);
  const statusEpoch = useRef(0);

  const loadStatus = useCallback(async () => {
	const epoch = ++statusEpoch.current;
    try {
      const response = await securityRequest(`backup-codes/${user.id}`, "GET");
      if (response.ok && epoch === statusEpoch.current) {
        const data = await response.json();
        setRemaining(data.remaining_count);
      }
    } catch {
      enqueueSnackbar("バックアップコードの状態を取得できませんでした。", { variant: "error" });
    }
	finally { if (epoch === statusEpoch.current) setLoaded(true); }
  }, [user.id]);

  useEffect(() => {
    void loadStatus();
  }, [loadStatus]);

  const regenerate = async () => {
	statusEpoch.current++;
    setRegenerating(true);
    try {
      await stepUp("backup");
      const response = await securityRequest(`backup-codes/${user.id}/regenerate`);
      if (!response.ok) throw new Error();
      const data = await response.json();
      setCodes(data.codes);
      setRemaining(data.codes.length);
      window.dispatchEvent(
        new CustomEvent("backup-codes-updated", {
          detail: { remainingCount: data.codes.length },
        }),
      );
    } catch {
      enqueueSnackbar("バックアップコードを発行できませんでした。", { variant: "error" });
    } finally {
      setRegenerating(false);
    }
  };

  return (
    <Stack spacing={2}>
      <Stack direction="row" spacing={1.5} sx={{ alignItems: "center" }}>
        <Typography variant="h6" component="h4">復旧方法</Typography>
        <Divider sx={{ flexGrow: 1 }} />
      </Stack>
      <Typography variant="body2" color="text.secondary">
        パスキーを利用できない場合に、一度だけ使えるバックアップコードです。
      </Typography>
      <Stack direction={{ xs: "column", sm: "row" }} spacing={2} sx={{ alignItems: { sm: "center" } }}>
        <Typography variant="body2">
          未使用コード: {remaining === null ? "確認中" : `${remaining} 件`}
        </Typography>
        <Button variant="outlined" onClick={() => void regenerate()} disabled={regenerating || !loaded}>
          {remaining ? "バックアップコードを再発行" : "バックアップコードを発行"}
        </Button>
      </Stack>
      <Dialog open={codes !== null} onClose={() => setCodes(null)} fullWidth maxWidth="sm">
        <DialogTitle>バックアップコードを安全な場所に保存してください</DialogTitle>
        <DialogContent>
          <Typography variant="body2" sx={{ mb: 2 }}>
            このコードは再表示できません。再発行すると以前のコードは使えなくなります。
          </Typography>
          <Stack component="code" spacing={1} sx={{ p: 2, bgcolor: "action.hover", borderRadius: 1 }}>
            {codes?.map((code) => (
              <Typography key={code} component="span" sx={{ fontFamily: "monospace" }}>
                {code}
              </Typography>
            ))}
          </Stack>
        </DialogContent>
        <DialogActions><Button onClick={() => setCodes(null)}>保存しました</Button></DialogActions>
      </Dialog>
    </Stack>
  );
}
