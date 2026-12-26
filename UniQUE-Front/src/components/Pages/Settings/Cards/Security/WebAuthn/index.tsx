"use client";
import { Button, FormControlLabel, Stack, Switch, Typography } from "@mui/material";
import { enqueueSnackbar } from "notistack";
import { useCallback, useEffect, useState } from "react";
import type { UserData } from "@/classes/types/User";
import { registerPasskey, securityRequest, stepUp } from "@/libs/security";

export default function WebAuthnSection({user}:{user:UserData}) {
  const [keys,setKeys]=useState<{id:string;created_at:string}[]>([]), [remaining,setRemaining]=useState<number|null>(null), [disabled,setDisabled]=useState(false),[busy,setBusy]=useState(false),[supported,setSupported]=useState(false);
  const refresh=useCallback(async()=>{const [k,b,s]=await Promise.all([`webauthn/credentials/${user.id}`,`backup-codes/${user.id}`,`webauthn/settings/${user.id}`].map(async path=>(await securityRequest(path,"GET")).json()));setKeys(k);setRemaining(b.remaining_count);setDisabled(s.passkey_only)},[user.id]);
  useEffect(()=>{setSupported(typeof PublicKeyCredential!=="undefined" && !!PublicKeyCredential.parseCreationOptionsFromJSON);const update=()=>{void refresh().catch(()=>setRemaining(null))};update();window.addEventListener("backup-codes-updated",update);window.addEventListener("totp-updated",update);return()=>{window.removeEventListener("backup-codes-updated",update);window.removeEventListener("totp-updated",update)}},[refresh]);
  async function run(operation:()=>Promise<unknown>) {setBusy(true);try{await operation();await refresh();enqueueSnackbar("設定を更新しました。",{variant:"success"})}catch{enqueueSnackbar("本人確認または設定変更に失敗しました。",{variant:"error"})}finally{setBusy(false)}}
  const reasons=[!keys.length&&"パスキーを登録してください。",remaining===null?"バックアップコードの状態を確認できていません。":remaining===0&&"バックアップコードを発行してください。",user.isTotpEnabled&&"TOTP を無効化してください。"].filter(Boolean);
  return <Stack spacing={2}><Typography variant="h6">パスキー</Typography>
    <Button disabled={!supported||busy} onClick={()=>void run(registerPasskey)}>パスキーを追加</Button>
    {keys.map(k=><Stack key={k.id} direction="row" spacing={2}><Typography>登録日: {new Date(k.created_at).toLocaleDateString()}</Typography><Button disabled={busy||(disabled&&keys.length<=1)} onClick={()=>void run(async()=>{await stepUp(`delete-key:${k.id}`);await securityRequest(`webauthn/credentials/${k.id}`,"DELETE")})}>削除</Button></Stack>)}
    <FormControlLabel label="パスワードを無効化してログイン" control={<Switch checked={disabled} disabled={busy||(!disabled&&reasons.length>0)} onChange={(_,on)=>{if(on&&!window.confirm("パスワードを無効化しますか？ 復旧用のバックアップコードを安全な場所に保存してください。"))return;void run(async()=>{await stepUp(on?"password-disable":"password-enable");await securityRequest(`webauthn/settings/${user.id}`,"PUT",{passkey_only:on});window.dispatchEvent(new Event("password-policy-updated"))})}}/>}/>
    {!disabled&&reasons.map(reason=><Typography key={String(reason)} variant="caption">{reason}</Typography>)}
  </Stack>;
}
