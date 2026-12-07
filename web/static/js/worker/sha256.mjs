/*
@licstart  The following is the entire license notice for the
JavaScript code in this page.

Copyright (c) 2025 Xe Iaso <xe.iaso@techaro.lol>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.

Includes code from https://github.com/aws/aws-sdk-js-crypto-helpers which is
used under the terms of the Apache 2 license.

@licend  The above is the entire license notice
for the JavaScript code in this page.
*/
(()=>{var C=new Uint32Array([1116352408,1899447441,3049323471,3921009573,961987163,1508970993,2453635748,2870763221,3624381080,310598401,607225278,1426881987,1925078388,2162078206,2614888103,3248222580,3835390401,4022224774,264347078,604807628,770255983,1249150122,1555081692,1996064986,2554220882,2821834349,2952996808,3210313671,3336571891,3584528711,113926993,338241895,666307205,773529912,1294757372,1396182291,1695183700,1986661051,2177026350,2456956037,2730485921,2820302411,3259730800,3345764771,3516065817,3600352804,4094571909,275423344,430227734,506948616,659060556,883997877,958139571,1322822218,1537002063,1747873779,1955562222,2024104815,2227730452,2361852424,2428436474,2756734187,3204031479,3329325298]),u=new Uint32Array(64);function E(t){let x=t.length,o=x+9+63>>6<<6,A=new Uint8Array(o);A.set(t),A[x]=128;let c=new DataView(A.buffer);c.setUint32(o-8,Math.floor(x/536870912)),c.setUint32(o-4,x<<3>>>0);let h=1779033703,b=3144134277,d=1013904242,y=2773480762,g=1359893119,s=2600822924,f=528734635,r=1541459225;for(let w=0;w<o;w+=64){for(let e=0;e<16;e++)u[e]=c.getUint32(w+e*4);for(let e=16;e<64;e++){let l=u[e-15],i=u[e-2],k=(l>>>7|l<<25)^(l>>>18|l<<14)^l>>>3,H=(i>>>17|i<<15)^(i>>>19|i<<13)^i>>>10;u[e]=u[e-16]+k+u[e-7]+H|0}let a=h,U=b,p=d,M=y,n=g,S=s,m=f,v=r;for(let e=0;e<64;e++){let l=(n>>>6|n<<26)^(n>>>11|n<<21)^(n>>>25|n<<7),i=v+l+(n&S^~n&m)+C[e]+u[e]|0,H=((a>>>2|a<<30)^(a>>>13|a<<19)^(a>>>22|a<<10))+(a&U^a&p^U&p)|0;v=m,m=S,S=n,n=M+i|0,M=p,p=U,U=a,a=i+H|0}h=h+a|0,b=b+U|0,d=d+p|0,y=y+M|0,g=g+n|0,s=s+S|0,f=f+m|0,r=r+v|0}let W=new Uint8Array(32),B=new DataView(W.buffer);return[h,b,d,y,g,s,f,r].forEach((w,a)=>B.setUint32(a*4,w>>>0)),W}var V=new TextEncoder,D=()=>{var t;return navigator.userAgent.includes("Firefox")||navigator.userAgent.includes("Goanna")?!1:self.isSecureContext&&typeof((t=crypto==null?void 0:crypto.subtle)==null?void 0:t.digest)=="function"},T=D()?async t=>new Uint8Array(await crypto.subtle.digest("SHA-256",V.encode(t))):async t=>E(V.encode(t)),j=t=>Array.from(t).map(x=>x.toString(16).padStart(2,"0")).join("");addEventListener("message",async({data:t})=>{let{data:x,difficulty:o,threads:A}=t,c=t.nonce,h=c===0,b=0,d=Math.floor(o/2),y=o%2!==0;for(;;){let g=await T(x+c),s=new Uint8Array(g),f=!0;for(let r=0;r<d;r++)if(s[r]!==0){f=!1;break}if(f&&y&&s[d]>>4!==0&&(f=!1),f){let r=j(s);postMessage({hash:r,data:x,difficulty:o,nonce:c});return}c+=A,b++,c%1!==0&&(c=Math.trunc(c)),h&&(b&1023)===0&&postMessage(c)}});})();
