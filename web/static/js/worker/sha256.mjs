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
(()=>{var S=new Int32Array([1116352408,1899447441,3049323471,3921009573,961987163,1508970993,2453635748,2870763221,3624381080,310598401,607225278,1426881987,1925078388,2162078206,2614888103,3248222580,3835390401,4022224774,264347078,604807628,770255983,1249150122,1555081692,1996064986,2554220882,2821834349,2952996808,3210313671,3336571891,3584528711,113926993,338241895,666307205,773529912,1294757372,1396182291,1695183700,1986661051,2177026350,2456956037,2730485921,2820302411,3259730800,3345764771,3516065817,3600352804,4094571909,275423344,430227734,506948616,659060556,883997877,958139571,1322822218,1537002063,1747873779,1955562222,2024104815,2227730452,2361852424,2428436474,2756734187,3204031479,3329325298]),H=[1779033703,3144134277,1013904242,2773480762,1359893119,2600822924,528734635,1541459225],A=new Int32Array(64);function y(n,x,f,a){for(let c=0;c<16;c++)A[c]=x[f+c];for(let c=16;c<64;c++){let l=A[c-15],i=A[c-2],m=(l>>>7|l<<25)^(l>>>18|l<<14)^l>>>3,g=(i>>>17|i<<15)^(i>>>19|i<<13)^i>>>10;A[c]=A[c-16]+m+A[c-7]+g|0}let r=n[0],s=n[1],t=n[2],o=n[3],e=n[4],b=n[5],d=n[6],h=n[7];for(let c=0;c<64;c++){let l=(e>>>6|e<<26)^(e>>>11|e<<21)^(e>>>25|e<<7),i=h+l+(e&b^~e&d)+S[c]+A[c]|0,g=((r>>>2|r<<30)^(r>>>13|r<<19)^(r>>>22|r<<10))+(r&s^r&t^s&t)|0;h=d,d=b,b=e,e=o+i|0,o=t,t=s,s=r,r=i+g|0}a[0]=n[0]+r,a[1]=n[1]+s,a[2]=n[2]+t,a[3]=n[3]+o,a[4]=n[4]+e,a[5]=n[5]+b,a[6]=n[6]+d,a[7]=n[7]+h}var I=(n,x,f)=>{n[x>>2]|=f<<24-8*(x&3)};function u(n){let x=new Int32Array(H),f=n.length>>6,a=new Int32Array(16);for(let e=0;e<f;e++){a.fill(0);for(let b=0;b<64;b++)I(a,b,n[e*64+b]);y(x,a,0,x)}let r=n.length-f*64,s=new Int32Array(32);for(let e=0;e<r;e++)I(s,e,n[f*64+e]);let t=new Int32Array(32),o=new Int32Array(8);return e=>{let b=String(e);t.set(s);let d=r;for(let c=0;c<b.length;c++)I(t,d++,b.charCodeAt(c));I(t,d,128);let h=(n.length+b.length)*8;return d<56?(t[15]=h,y(x,t,0,o)):(t[31]=h,y(x,t,0,o),y(o,t,16,o)),o}}function w(n,x){let f=x>>3;for(let r=0;r<f;r++)if(n[r]!==0)return!1;let a=x&7;return a===0||n[f]>>>32-4*a===0}var p=n=>Array.from(n,x=>(x>>>0).toString(16).padStart(8,"0")).join("");addEventListener("message",({data:n})=>{let{data:x,difficulty:f,threads:a}=n,r=u(new TextEncoder().encode(x)),s=n.nonce===0,t=0;for(let o=n.nonce;;o+=a){let e=r(o);if(w(e,f)){postMessage({hash:p(e),data:x,difficulty:f,nonce:o});return}s&&(++t&8191)===0&&postMessage(o)}});})();
