"use client";

export async function securityRequest(path:string, method="POST", data?:unknown, ceremony?:string) {
  const res = await fetch(`/api/security/${path}`,{method,headers:{"Content-Type":"application/json",...(ceremony?{"X-Ceremony":ceremony}:{})},body:data===undefined?undefined:JSON.stringify(data),cache:"no-store"});
  if (!res.ok) throw new Error("本人確認または設定変更に失敗しました。");
  return res;
}

type Start = { ceremony:string; options:{publicKey:PublicKeyCredentialRequestOptionsJSON} };
async function assertPasskey(start:Start,path:string){
  const publicKey = PublicKeyCredential.parseRequestOptionsFromJSON(start.options.publicKey);
  const credential = await navigator.credentials.get({publicKey}) as PublicKeyCredential|null;
  if (!credential) throw new Error("認証をキャンセルしました。");
  await securityRequest(path,"POST",credential.toJSON(),start.ceremony);
}
export async function passkeyLogin(){
  const path="security/ceremony/login";
  await assertPasskey(await (await securityRequest(`${path}/begin`)).json(),`${path}/finish`);
}

// Keep secrets out of form actions, URLs and browser storage.
function askSecret(label:string):Promise<string>{
  return new Promise((resolve,reject)=>{
    const dialog=document.createElement("dialog"), form=document.createElement("form"), field=document.createElement("input"), text=document.createElement("label"), submit=document.createElement("button"), cancel=document.createElement("button");
    dialog.setAttribute("aria-label","セキュリティ設定の本人確認");form.method="dialog";text.textContent=label;field.type="password";field.required=true;field.autocomplete=label==="現在のパスワード"?"current-password":"one-time-code";text.append(field);submit.textContent="確認";cancel.type="button";cancel.textContent="キャンセル";cancel.onclick=()=>dialog.close();form.append(text,submit,cancel);dialog.append(form);document.body.append(dialog);
    form.onsubmit=e=>{e.preventDefault();dialog.close("ok")};dialog.onclose=()=>{const v=field.value;field.value="";dialog.remove();if(dialog.returnValue==="ok")resolve(v);else reject(new Error("本人確認をキャンセルしました。"))};dialog.showModal();field.focus();
  });
}
export async function stepUp(purpose:string){
  const path=`security/step/${purpose}`;const result=await (await securityRequest(`${path}/begin`)).json();
  if(result.method==="passkey")return assertPasskey(result.start,`${path}/finish`);
	if(result.method==="recovery") return securityRequest(`${path}/finish`);
  if(result.method==="recovery-code") return securityRequest(`${path}/finish`,"POST",{secret:await askSecret("未使用のバックアップコード")});
  const label=({password:"現在のパスワード",totp:"認証アプリのコード",recovery:"未使用のバックアップコード"} as Record<string,string>)[result.method];if(!label)throw new Error("本人確認方法が見つかりません。");
  await securityRequest(`${path}/finish`,"POST",{secret:await askSecret(label)});
}

export async function registerPasskey(){
  await stepUp("register");const path="security/ceremony/register";
  const start=await (await securityRequest(`${path}/begin`)).json();
  const publicKey=PublicKeyCredential.parseCreationOptionsFromJSON(start.options.publicKey);
  const credential=await navigator.credentials.create({publicKey}) as PublicKeyCredential|null;
  if(!credential)throw new Error("登録をキャンセルしました。");
  await securityRequest(`${path}/finish`,"POST",credential.toJSON(),start.ceremony);
}
