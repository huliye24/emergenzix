import {Workbook,SpreadsheetFile} from '@oai/artifact-tool';
import fs from 'node:fs/promises';
const [file,notes,data]=JSON.parse(await fs.readFile('sheets.json','utf8'));
const wb=Workbook.create(), ink='#143654',font='Helvetica Neue',ls=[];
function sheet(name,title,n){
 const s=wb.worksheets.add(name);ls.push(name);s.showGridLines=false;s.freezePanes.freezeRows(5);
 let rg=(row,col,h,w)=>s.getRangeByIndexes(row-1,col-1,h,w);
 rg(1,1,1,1).format.columnWidth=2.83203125;
 let tr=rg(2,2,1,n);rg(2,2,1,Math.min(6,n)).merge();s.getRange('B2').values=[[title]];
 tr.format.font={name:font,size:14,bold:true,color:ink};tr.format.rowHeight=24;
 tr.format.borders={bottom:{style:'thin',color:ink}};
 s.getRange('B3').values=[[name]];s.getRange('B3').format.font={name:font,size:10,bold:true,color:'#287979'};
 return [s,rg]
}
function head(x,v){
 x.values=[v];x.format.fill=ink;x.format.font={name:font,size:10,bold:true,color:'#FFFFFF'};
 x.format.rowHeight=19;x.format.horizontalAlignment='center';
}
function body(x){x.format.font={name:font,size:10,color:'#213444'};x.format.rowHeight=14;}
let [s,b]=sheet('研究结果','Reho E04   /   信息寿命与状态可辨识性边界',7);
[20,17,17,17,17,17,17].forEach((w,i)=>b(5,i+2,1,1).format.columnWidth=w);
b(5,4,1,5).merge();head(b(5,2,1,2),['主检验','冻结判定']);head(b(5,4,1,1),['32 步证据']);
body(b(6,2,4,7));notes.forEach((v,i)=>{b(6+i,4,1,5).merge();b(6+i,2,1,3).values=[v];});
head(b(12,2,1,7),['持续步数 / σ','A1 增益','A3 增益','A4 增益','A3 下界','A3 上界','D3 主动覆盖']);
b(12,2,1,7).format.rowHeight=14;body(b(13,2,4,7));b(13,3,4,6).setNumberFormat('0.00%;(0.00%);0.00%');
[0,1,9,10].forEach((g,i)=>{
 b(13+i,2,1,1).values=[[(g<2?'40':'5')+' 步 / '+[1,3,1,3][i]]];
 let j=6+g*60+3;
 b(13+i,3,1,6).formulas=[['P'+(j+5),'P'+(j+25),'P'+(j+30),'Q'+(j+25),'R'+(j+25)].map(x=>"='路径评分'!"+x).concat(["='距离选择'!I"+(13+8*g)])];
});
['每格 32 条封存轨迹，每条 5 个原点。区间按整条轨迹配对重采样 10,000 次。','A1 使用冻结参数。A3 已知当前状态，A4 只知道机制。增益均对照同距 A0。','M0 只发出报警。它的 UNKNOWN 为占位记录。空值表示不适用或没有样本。','主格以外的结果仅用于敏感度分析。逐轨迹原始观测、路径和选择记录见证据包。','冻结记录见 PROTOCOL.md 和 results/sealed/decisions.json。随机种子为 20270104。'].forEach((v,i)=>{let x=b(19+i,2,1,7);x.merge();body(x);b(19+i,2,1,1).values=[[v]];});
for(const [name,[title,path,h,rows]] of Object.entries(data)){
 const [sh,rg]=sheet(name,title,h.length);
 rg(3,3,1,Math.min(5,h.length-1)).merge();rg(3,3,1,1).values=[[path]];body(rg(3,3,1,h.length-1));
 let x=rg(6,2,rows.length,h.length);x.values=rows;body(x);
 head(rg(5,2,1,h.length),h);
 h.forEach((key,j)=>{
  const a=rg(6,2+j,rows.length,1);a.format.columnWidth=Math.max(15,3+key.length*1.25);
  const vs=rows.map(r=>r[j]).filter(v=>v!==null);
  if(vs.some(v=>typeof v==='number'&&!Number.isInteger(v))){
   a.setNumberFormat(key==='rho'?'0.000E+00':/^(coverage|abstain|rate|miss|gain|high|low)$/.test(key)&&name!=='诊断差异'?'0.00%;(0.00%);0.00%':'0.00000;(0.00000);0.00000');
  }
 });
}
wb.recalculate();
console.log((await wb.inspect({kind:'table',range:'研究结果!B12:H16',include:'values,formulas',tableMaxRows:5,tableMaxCols:7})).ndjson);
console.log((await wb.inspect({kind:'match',searchTerm:'#REF!|#DIV/0!|#VALUE!|#NAME\\?|#N/A|#NUM!|#NULL!|#SPILL!|#CALC!',options:{useRegex:true,maxResults:10}})).ndjson);
await fs.mkdir('previews',{recursive:true});
for(const [i,name] of ls.entries()){
 const img=await wb.render({sheetName:name,range:i?'A1:I9':'A1:H24',scale:1,format:'png'});
 await fs.writeFile('previews/'+i+'.png',new Uint8Array(await img.arrayBuffer()));
}
await(await SpreadsheetFile.exportXlsx(wb)).save(file);
