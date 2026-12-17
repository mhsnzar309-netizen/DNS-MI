import {jalali} from '../calendar';
const token = location.hash.slice(1);
const el=(id:string)=>document.getElementById(id)!;
const message=el('status'), address=el('address');
const button=el('register') as HTMLButtonElement, probe=el('probe') as HTMLButtonElement;
async function request(ip='',check='') {
  const response=await fetch('register',{method:'POST',credentials:'omit',headers:{'Content-Type':'application/json'},body:JSON.stringify({token,ip,probe:check})});
  if (!response.ok) throw response.status;
  return response.json();
}
async function refresh(ip='') {
  button.disabled=true;
  try {
    if (ip) await request(ip);
    const data=await request();
    el('account').textContent=data.name;
    const remaining=data.limit ? Math.max(0,data.limit-data.used/1e9).toFixed(2)+' گیگابایت' : 'نامحدود';
    el('details').textContent='حجم باقی‌مانده '+remaining+' · '+data.count+' از '+data.slots+' جایگاه IP · '+data.left+' ثبت باقی‌مانده امروز';
    address.textContent=data.ip;
    el('expires').textContent='اعتبار لینک تا پایان '+jalali(data.expires)+' به وقت سرور';
    message.textContent=data.registered ? 'این IP ثبت شده است. DNS دریافتی از مدیر را روی دستگاه تنظیم و اتصال را تست کنید.' : data.count>=data.slots ? 'با تأیید، این IP جایگزین قدیمی‌ترین آدرس حساب می‌شود.' : 'از شبکه‌ای که برای DNS استفاده می‌کنید، IP را تأیید کنید.';
    address.hidden=false;
    probe.hidden=!data.registered;
    button.hidden=data.registered || !data.left;
    button.onclick=()=>refresh(data.ip);
  } catch (status) {
    button.hidden=probe.hidden=true;
    message.textContent=status===409?'IP تغییر کرده یا قبلاً ثبت شده است. صفحه را تازه کنید.':status===400?'با IP عمومی و بدون پراکسی وارد شوید.':status===429?'سقف ثبت روزانه تکمیل شده است.':status===403 || status===410?'لینک منقضی یا غیرفعال است یا دسترسی ندارید. با مدیر تماس بگیرید.':'ارتباط برقرار نشد. صفحه را تازه کنید.';
  } finally {button.disabled=false;}
}
probe.onclick=async()=>{
  probe.disabled=true;
  const name=Array.from(crypto.getRandomValues(new Uint8Array(16)),b=>b.toString(16).padStart(2,'0')).join('')+'.dns-ui-check.example.com';
  el('result').textContent='در انتظار درخواست DNS…';
  const img=new Image();
  img.referrerPolicy='no-referrer';
  img.src='https://'+name+'/check';
  try {
    for(let i=0;i<4;i++){
      await new Promise(resolve=>setTimeout(resolve,1250));
      if ((await request('',name)).seen){el('result').textContent='اتصال تأیید شد. درخواست این مرورگر به DNS رسید.';return;}
    }
    el('result').textContent='درخواستی دیده نشد. تنظیم DNS دستگاه، DNS امن مرورگر و VPN را بررسی کنید.';
  } catch {el('result').textContent='تست کامل نشد. دوباره تلاش کنید.';}
  finally {probe.disabled=false;}
};
if (/^[\w-]{43}$/.test(token)) refresh();
else message.textContent='لینک ناقص است. لینک کامل را از مدیر دریافت کنید.';
