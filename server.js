const http=require('http'),fs=require('fs'),path=require('path');
const CUR=['USD','EUR','GBP','JPY','HKD','TWD','AUD','CAD','SGD','CHF','KRW'];
let cache={t:0,rates:null};
async function rates(){
 if(cache.rates&&Date.now()-cache.t<300000)return cache;
 const out={CNY:1};
 for(const c of CUR){
  for(let i=0;i<5&&!out[c];i++){
   try{
    const r=await fetch(`https://www.google.com/finance/quote/${c}-CNY?hl=zh-CN`,{headers:{'User-Agent':'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131 Safari/537.36','Accept-Language':'zh-CN'}});
    const t=await r.text(); const m=t.match(new RegExp(`"${c} / CNY",3,null,\\[([0-9.]+)`));
    if(m)out[c]=parseFloat(m[1]);
   }catch(e){}
   if(!out[c])await new Promise(r=>setTimeout(r,600));
  }
 }
 cache={t:Date.now(),rates:out}; return cache;
}
http.createServer(async(req,res)=>{
 if(req.url.startsWith('/api/rates')){try{const c=await rates();res.writeHead(200,{'Content-Type':'application/json'});res.end(JSON.stringify({rates:c.rates,time:c.t,source:'Google Finance'}))}catch(e){res.writeHead(502,{'Content-Type':'application/json'});res.end(JSON.stringify({error:String(e)}))}return}
 res.writeHead(200,{'Content-Type':'text/html;charset=utf-8'});res.end(fs.readFileSync(path.join(__dirname,'index.html')));
}).listen(process.env.PORT||6699);
