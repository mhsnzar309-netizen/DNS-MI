const persian = new Intl.DateTimeFormat('fa-IR-u-nu-latn', {year:'numeric', month:'2-digit', day:'2-digit', timeZone:'UTC'});
export function jalali(iso:string) {
  return iso ? persian.format(new Date(iso)).replace(/[^0-9/]/g,'') : '';
}
export function gregorian(value:string) {
  const x = value.trim().replace(/[۰-۹]/g,d=>String('۰۱۲۳۴۵۶۷۸۹'.indexOf(d))).replace(/-/g,'/');
  if (!/^\d{4}\/\d{1,2}\/\d{1,2}$/.test(x)) return '';
  const [year,m,d] = x.split('/').map(Number);
  if (year<1000 || year>3000) return '';
  const key = [year,String(m).padStart(2,'0'),String(d).padStart(2,'0')].join('/');
  let low = 0, high = 370;
  while (low<=high) {
    const mid = Math.floor((low+high)/2);
    const iso = new Date(Date.UTC(year+621,2,19+mid)).toISOString().slice(0,10);
    const date = jalali(iso);
    if (date===key) return iso;
    if (date<key) low=mid+1; else high=mid-1;
  }
  return '';
}
