"use client";
import { useEffect } from "react";
import { getSession, signOut } from "next-auth/react";
export function AccountSessionWatcher() {
  useEffect(()=>{
    let active=true;let running=false;
    async function check(){if(running||document.visibilityState!=="visible")return;running=true;try{const session=await getSession();if(active&&!session){await signOut({redirect:false});window.location.reload();}}catch{}finally{running=false;}}
    const timer=setInterval(()=>void check(),30000);const focus=()=>void check();window.addEventListener("focus",focus);
    return()=>{active=false;clearInterval(timer);window.removeEventListener("focus",focus);};
  },[]);
  return null;
}
