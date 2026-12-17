// Translate interface labels only. Keep client records, logs and API payloads intact.
const labels = new Map<string,string>();
for (const line of `Overview|نمای کلی
Nodes|سرورها
Clients|کاربران
Settings|تنظیمات
Logs|گزارش‌ها
Theme|پوسته
Customize|شخصی‌سازی
Lock|قفل
Server healthy|سرور سالم است
Whitelist mode|فهرست مجاز
Public mode|حالت عمومی
Add client|افزودن کاربر
Edit client|ویرایش کاربر
Name|نام
IPs|آدرس‌های IP
DNS groups|گروه‌های DNS
Usage|مصرف
After limit|پس از سقف
Expires|انقضا
Loading…|در حال بارگیری…
Public mode is on|حالت عمومی فعال است
Anyone can use the resolver, so clients do not apply. In whitelist mode only your clients can, each with its own limits.|در حالت عمومی همه به DNS دسترسی دارند. برای اعمال محدودیت‌ها فهرست مجاز را فعال کنید.
Switch to whitelist mode|فعال‌سازی فهرست مجاز
Enabled|فعال
IP registration|ثبت IP
Create link|ساخت لینک
Copy link|کپی لینک
All|همه
Selected|انتخاب‌شده
Traffic limit|سقف ترافیک
0 means no limit.|صفر یعنی نامحدود
Speed after limit|سرعت پس از اتمام حجم
0 stops the client at the limit.|صفر دسترسی را پس از اتمام حجم قطع می‌کند.
Reset usage|بازنشانی مصرف
Never|هرگز
Every month|هر ماه
Every week|هر هفته
Every day|هر روز
Cancel|انصراف
Save|ذخیره
Delete|حذف
Edit|ویرایش
Close|بستن
Search name or IP|جستجوی نام یا IP
No client matches|کاربری پیدا نشد
No clients yet. Add a client and set an expiry date.|کاربری ندارید. یک کاربر با تاریخ انقضا بسازید.
Save an active client with an expiry date first.|ابتدا کاربر فعال را با تاریخ انقضا ذخیره کنید.
Link copied|لینک کپی شد
Sign in to the panel|ورود به پنل
Username|نام کاربری
Password|رمز عبور
Authenticator code|کد احراز هویت
Sign in|ورود
Locked out? Run|دسترسی ندارید؟ دستور
on the server and pick|را روی سرور اجرا و این گزینه را انتخاب کنید
Change username and password|تغییر نام کاربری و رمز عبور
Stays signed in for 7 days|ورود تا ۷ روز معتبر است
Live DNS queries|درخواست‌های زندهٔ DNS
Proxied|پروکسی
Direct|مستقیم
Time|زمان
Country|کشور
Client|کاربر
Query|درخواست
Type|نوع
Answer|پاسخ
DNS server|سرور DNS
Restart|راه‌اندازی مجدد
Stop|توقف
Host|میزبان
Answer mix · last 5 min|توزیع پاسخ‌ها در ۵ دقیقهٔ اخیر
Top SNI · 1h|نام‌های پرتکرار در یک ساعت اخیر
Stop the DNS server?|سرور DNS متوقف شود؟
Stop DNS server|توقف سرور DNS
New group|گروه جدید
Domains|دامنه‌ها
Layer|لایه
Forward to|ارسال به
Queries · 24h|درخواست‌های ۲۴ ساعت
Edit group|ویرایش گروه
Geo files|فایل‌های جغرافیایی
Layer 7|لایهٔ ۷
Layer 4|لایهٔ ۴
Ports|پورت‌ها
Add port|افزودن پورت
Add node|افزودن سرور
Edit node|ویرایش سرور
Address|آدرس
Layers|لایه‌ها
Pool IPs|مجموعهٔ IP
Node port|پورت سرور
Install|نصب
Or Docker|یا داکر
New install command|دستور نصب جدید
Export|خروجی
DNS queries|درخواست‌های DNS
Connections|اتصال‌ها
Panel audit|رویدادهای پنل
System|سیستم
Live queries|درخواست‌های زنده
Group|گروه
Started|شروع
Destination|مقصد
Node / slot|سرور و جایگاه
Duration|مدت
Sent / recv|ارسال و دریافت
Result|نتیجه
Event|رویداد
Details|جزئیات
From|از
All components|همهٔ اجزا
General|عمومی
DNS Server|سرور DNS
Backup|پشتیبان
Telegram|تلگرام
Account|حساب
Update|به‌روزرسانی
Panel|پنل
Listen IP|آدرس شنود
Empty listens on every address.|خالی یعنی همهٔ آدرس‌ها
Port|پورت
URI path|مسیر پنل
Access|دسترسی
Open Clients|مدیریت کاربران
Traffic limit per IP|سقف ترافیک هر IP
Delete logs older than 1 month|حذف گزارش‌های قدیمی‌تر از یک ماه
Database size|حجم پایگاه داده
No certificate|بدون گواهی
Domain or IP|دامنه یا IP
Method|روش
Custom certificate|گواهی سفارشی
Email|ایمیل
(optional)|اختیاری
Certificate path|مسیر گواهی
Key path|مسیر کلید
Auto renew|تمدید خودکار
Get certificate|دریافت گواهی
Service|سرویس
Listeners|درگاه‌ها
Protocol|پروتکل
Resolving|پاسخ‌دهی
Upstream servers|سرورهای بالادستی
Cache|حافظهٔ موقت
Answer TTL|زمان اعتبار پاسخ
Source|منبع
Bundled copy|نسخهٔ همراه برنامه
Loaded|بارگیری‌شده
Update interval|فاصلهٔ به‌روزرسانی
Every 6 hours|هر ۶ ساعت
Every 12 hours|هر ۱۲ ساعت
Every 24 hours|هر ۲۴ ساعت
Every 7 days|هر هفته
Update now|به‌روزرسانی
Download|دانلود
Restore|بازیابی
Choose files|انتخاب فایل
Bot|ربات
Bot token|توکن ربات
Admin chat ID|شناسهٔ چت مدیر
Connect through|اتصال از طریق
Notifications|اعلان‌ها
Login|ورود
Failed login|ورود ناموفق
Node down|قطعی سرور
Client expiry and usage|انقضا و مصرف کاربران
Certificate expiry|انقضای گواهی
Send backups|ارسال پشتیبان
Interval|فاصلهٔ زمانی
Encryption password|رمز پشتیبان
Send test|ارسال آزمایشی
Base URL|آدرس پایه
API documentation|مستندات API
Tokens|توکن‌ها
New token|توکن جدید
Token|توکن
Created|ساخته‌شده
Last used|آخرین استفاده
Installed|نصب‌شده
Available|در دسترس
What's new|تغییرات
Update nodes too|به‌روزرسانی هم‌زمان سرورها
Check for updates daily|بررسی روزانهٔ نسخهٔ جدید
Check now|بررسی
Current password|رمز فعلی
New password|رمز جدید
Two-factor (TOTP)|تأیید دومرحله‌ای
Back up|تهیهٔ پشتیبان
Verify checksum|بررسی صحت فایل
Create|ساخت
Restore this backup?|این پشتیبان بازیابی شود؟
Files|فایل‌ها
Copy|کپی`.split('\n')) {
  const [key,value]=line.split('|');
  labels.set(key,value);
}
function translate(node:Node) {
  if(node.nodeType===Node.TEXT_NODE) {
    if(node.parentElement?.closest('style,script,code,pre,textarea,tbody,svg,[contenteditable],option:not([value])')) return;
    const value=node.nodeValue||'', key=value.trim();
    const fa=labels.get(key);
    if(fa) node.nodeValue=value.replace(key,fa);
    return;
  }
  if(!(node instanceof HTMLElement) || node.matches('script,style,tbody,pre,code'))return;
  for(const name of ['placeholder','aria-label','title']){
    const value=labels.get(node.getAttribute(name)||'');
    if(value)node.setAttribute(name,value);
  }
  node.childNodes.forEach(translate);
}
export function localize() {
  document.documentElement.lang='fa';
  document.documentElement.dir='rtl';
  translate(document.body);
  new MutationObserver(records=>records.forEach(r=>r.addedNodes.forEach(translate))).observe(document.body,{subtree:true,childList:true});
}
