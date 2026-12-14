'use strict';

const get=id=>document.getElementById(id);
function add(parent,tag,text='',className=''){
 const node=document.createElement(tag);
 node.textContent=text;
 if(className)node.className=className;
 parent.append(node);
 return node;
}
function stored(key,fallback){
 try{return JSON.parse(localStorage.getItem(key))??fallback}catch{return fallback}
}
function remember(key,value){
 try{localStorage.setItem(key,JSON.stringify(value));return true}catch{return false}
}

const groups=[
 ['Books of Moses','GEN EXO LEV NUM DEU'],
 ['History','JOS JDG RUT 1SA 2SA 1KI 2KI 1CH 2CH 1ES EZR NEH TOB JDT EST 1MA 2MA 3MA 4MA'],
 ['Poetry and wisdom','PSA MAN JOB PRO ECC SNG WIS SIR'],
 ['Prophets','HOS AMO MIC JOL OBA JON NAM HAB ZEP HAG ZEC MAL ISA JER BAR LAM LJE EZK DAN S3Y SUS BEL'],
 ['Gospels','MAT MRK LUK JHN'],
 ['History','ACT'],
 ['Letters of Paul','ROM 1CO 2CO GAL EPH PHP COL 1TH 2TH 1TI 2TI TIT PHM HEB'],
 ['General epistles','JAS 1PE 2PE 1JN 2JN 3JN JUD'],
 ['Prophecy','REV']
].map(([title,codes])=>[title,codes.split(' ')]);
const shortNames={'eng-web':'WEB','eng-lxx2012':'LXX',srp1868:'СРП',grcbyz:'ΕΛ'};
const titles={'eng-web':'World English Bible','eng-lxx2012':'Septuagint · LXX2012',srp1868:'Вук Караџић',grcbyz:'Πατριαρχικό κείμενο'};
const testaments=['old','new'];
const narrow=matchMedia('(max-width:960px)');
const compact=matchMedia('(max-width:780px)');
const phone=matchMedia('(max-width:440px)');
const smallPhone=matchMedia('(max-width:370px)');
const edition=get('edition'), query=get('query'), books=get('books');
const requests=new Map();
const ntEditions=['eng-web','srp1868','grcbyz'];
let catalog,order,passage,version='eng-web',requestID=0;
const name=book=>catalog.Books[book];
const chapters=book=>catalog.Chapters[book];
const isNew=book=>order.indexOf(book)>=order.indexOf('MAT');
const chapterName=r=>name(r.book)+' '+r.chapter;
const editionFor=r=>isNew(r.book)?version:'eng-lxx2012';
function label(r){
 if(r.from==null&&r.to==null)return chapterName(r);
 const start=r.from??r.first,end=r.to??r.last;
 return chapterName(r)+':'+start+(start===end?'':'–'+end);
}

async function readJSON(path){
 const response=await fetch(path);
 if(!response.ok)throw Error('Unable to load '+path);
 return response.json();
}
async function load(r){
 const file=r.book+'-'+Math.floor((r.chapter-1)/catalog.ChaptersPerFile)+'.json';
 if(!requests.has(file)){
  requests.set(file,readJSON(file).catch(err=>{requests.delete(file);throw err}));
 }
 const sections=await requests.get(file);
 const numbers=Object.values(sections).flatMap(ch=>Object.keys(ch[r.chapter]||{})).map(Number);
 if(!numbers.length)throw Error('Empty chapter');
 return {...r,sections,first:Math.min(...numbers),last:Math.max(...numbers)};
}
function target(text,translation){
 const url=new URL(location.href);
 url.hash='';
 url.search=new URLSearchParams({q:text,edition:translation});
 return url;
}
function route(){
 if(!catalog)return;
 const params=new URLSearchParams(location.search);
 const last=stored('oc-reading',{});
 const text=params.get('q')||(typeof last.text==='string'&&last.text)||'John 1';
 const translation=params.get('edition')||last.translation;
 go(text,ntEditions.includes(translation)?translation:'eng-web','replace');
}
window.onpopstate=route;

function displayVersion(){
 const selected=edition.value;
 get('version').querySelector('span').textContent=(compact.matches?shortNames:titles)[selected];
 get('version').title=titleFor(selected);
}
function displayChapter(){
 if(!passage)return;
 const r=passage.first;
 const full=name(r.book);
 const limit=smallPhone.matches?6:phone.matches?9:Infinity;
 get('bookName').textContent=chapterName(r).length>limit?r.book:full;
 get('chapterNumber').textContent=r.chapter;
 get('jump').title=chapterName(r);
 get('jump').setAttribute('aria-label',chapterName(r)+'. Choose book, chapter or verses');
}
smallPhone.onchange=phone.onchange=displayChapter;
function arrangeToolbar(){
 const copy=get('copy');
 if(compact.matches)document.querySelector('.links').prepend(copy);
 else document.querySelector('.actions').append(copy);
 if(passage)displayVersion();
}
compact.onchange=arrangeToolbar;
arrangeToolbar();
const titleFor=id=>catalog.Metadata[id].Title;
function setVersion(parts){
 const ids=parts.some(r=>isNew(r.book))?ntEditions:['eng-lxx2012'];
 edition.replaceChildren(...ids.map(id=>new Option(titleFor(id),id)));
 edition.value=ids.includes(version)?version:ids[0];
 displayVersion();
}
edition.onchange=()=>go(passage.text,edition.value);

function errorMessage(text,retry,action='Retry'){
 const box=get('message');
 box.textContent=text;
 if(retry)add(box,'button',action).onclick=retry;
 window.scrollTo(0,0);
}
async function go(text,translation=version,mode='push'){
 const token=++requestID;
 search.inert=false;
 let parts;
 try{parts=bibleReferences(text,catalog)}
 catch(error){
  errorMessage(error.message,passage?null:()=>go('John 1','eng-web','replace'),'Open John 1');
  query.value=text;
  query.focus();
  return;
 }
 get('message').textContent='Opening Scripture…';
 try{parts=await Promise.all(parts.map(load))}
 catch{
  if(token!==requestID)return;
  hideDrawer();
  if(passage)setVersion(passage.parts);
  errorMessage('This passage couldn’t load.',()=>go(text,translation,mode));
  return;
 }
 if(token!==requestID)return;
 const url=target(text,translation);
 if(url.href!==location.href)history[mode+'State'](null,'',url);
 version=translation;
 const first=parts[0];
 passage={text,translation,parts,first};
 get('toolbar').inert=books.parentNode.inert=search.inert=get('saved').disabled=false;
 const single=parts.length===1;
 query.value=single&&first.from==null&&first.to==null?'':text;
 setVersion(parts);
 displayChapter();
 document.title=(single?label(first):text)+' · Holy Bible · '+document.querySelector('.brand').textContent;
 get('message').textContent='';
 const valid=parts.every(r=>(r.from??r.first)>=r.first&&(r.from??r.first)<=r.last&&(r.to??r.last)<=r.last);
 if(valid)remember('oc-reading',{text,translation});
 get('save').disabled=!valid;
 get('passages').replaceChildren();
 for(const r of parts)render(r,!single);
 showBooks(first.book);
 updateNavigation();
 updateBookmark();
 hideDrawer();
 window.scrollTo(0,0);
}

function render(r,showVersion){
 const section=add(get('passages'),'section');
 const head=add(section,'div','','chapter');
 const ornament=get('ornament').content.cloneNode(true);
 const sprig=ornament.querySelector('.sprig');
 const other=sprig.cloneNode(true);
 other.setAttribute('transform','translate(300 0) scale(-1 1)');
 sprig.after(other);
 head.append(ornament);
 const gospel=groups[4][1].includes(r.book);
 const whole=r.from==null&&r.to==null;
 const desc=gospel?'The Gospel according to '+name(r.book):name(r.book);
 add(head,'div',desc,'eyebrow');
 add(head,'h1',whole?(r.book==='PSA'?'Psalm ':'Chapter ')+r.chapter:label(r));
 const id=editionFor(r);
 const meta=catalog.Metadata[id];
 if(showVersion)add(head,'div',meta.Title,'translation');
 if(!whole)add(head,'button','Read full chapter').onclick=()=>go(chapterName(r));
 const start=r.from??r.first, end=r.to??r.last;
 if(start<r.first||start>r.last||end>r.last){
  add(section,'p','Choose verses '+r.first+'–'+r.last+' in '+chapterName(r)+'.','note');
  return;
 }
 const container=add(section,'div','','verses');
 container.lang=meta.Language;
 const verses=r.sections[id]?.[r.chapter]||{};
 // Break longer stretches after a completed thought without changing the text.
 let paragraph,previous='';
 for(let n=start;n<=end;n++){
  const raw=verses[n];
  const note=!raw||raw.startsWith('† ');
  const newLine=r.book==='PSA'||!paragraph||note||
   (paragraph.textContent.length>=290&&/[.!?][”’"')]*$/.test(previous));
  if(newLine)paragraph=add(container,'p','',whole&&n===1&&!note&&r.book!=='PSA'?'opening':'');
  if(paragraph.childElementCount)paragraph.append(' ');
  const span=add(paragraph,'span','',note?'verse note':'verse');
  span.dataset.verse=[id,r.book,r.chapter,n].join('.');
  add(span,'sup',n);
  span.append(!raw?'Verse '+n+' is absent from this edition.':note?'WEB textual note · '+raw.slice(2):raw);
  if(note)paragraph=null;
  previous=raw||'';
 }
 if(r.book==='ROM'&&[14,16].includes(r.chapter))add(section,'p','The doxology is Romans 16:25–27 in Serbian and 14:24–26 in English and Greek.','note');
 if(container.textContent.includes('⌃'))add(section,'p','The mark ⌃ after “you” indicates a plural address.','note');
}

function adjacent(r,delta){
 const list=chapters(r.book);
 const ch=list[list.indexOf(r.chapter)+delta];
 if(ch)return {book:r.book,chapter:ch};
 const next=order[order.indexOf(r.book)+delta];
 if(next)return {book:next,chapter:chapters(next).at(delta===1?0:-1)};
}
function updateNavigation(){
 for(const [cls,delta] of [['prev',-1],['next',1]]){
  const r=adjacent(passage.parts.at(delta===1?-1:0),delta);
  for(const button of document.querySelectorAll('.'+cls)){
   button.disabled=!r;
   button.onclick=()=>go(chapterName(r));
   const text=r?chapterName(r):'';
   button.title=text;
   if(button.querySelector('span'))button.querySelector('span').textContent=text;
  }
 }
 get('turn').hidden=false;
}

function showBooks(expanded,testament=isNew(expanded)?'new':'old'){
 const fragment=document.createDocumentFragment();
 for(const id of testaments)get(id).setAttribute('aria-pressed',id===testament);
 for(const [title,codes] of groups){
  if(isNew(codes[0])!==(testament==='new'))continue;
  add(fragment,'h3',title);
  for(const book of codes){
   if(!chapters(book))continue;
   const open=book===expanded;
   const current=book===passage.first.book;
   const button=add(fragment,'button',name(book),'book'+(current?' current':''));
   button.insertAdjacentHTML('beforeend','<svg><use href="#right"/></svg>');
   button.setAttribute('aria-expanded',open);
   button.dataset.book=book;
   button.onclick=()=>{
    showBooks(open?null:book,testament);
    const anchor=books.querySelector('[data-book="'+book+'"]');
    anchor.focus({preventScroll:true});
    if(!open){
     const bounds=books.getBoundingClientRect();
     const overflow=anchor.nextSibling.getBoundingClientRect().bottom-bounds.bottom+8;
     books.scrollTop+=Math.min(anchor.getBoundingClientRect().top-bounds.top-12,Math.max(0,overflow));
    }
   };
   if(open){
    const grid=add(fragment,'div','','chapters');
    for(const ch of chapters(book)){
     const choose=add(grid,'button',ch);
     const text=name(book)+' '+ch;
     choose.setAttribute('aria-label',text);
     if(current&&ch===passage.first.chapter)choose.setAttribute('aria-current','page');
     choose.onclick=()=>go(text);
    }
   }
  }
 }
 books.replaceChildren(fragment);
 revealCurrent();
}
function revealCurrent(){
 const current=books.querySelector('[aria-current]');
 if(!current)return;
 const top=current.getBoundingClientRect().top-books.getBoundingClientRect().top;
 if(top<0||top>books.clientHeight-38)books.scrollTop+=top-books.clientHeight/2;
}
for(const id of testaments)get(id).onclick=()=>{
 showBooks(passage.first.book,id);books.scrollTop=0;revealCurrent();
};

function setDrawer(open){
 const drawer=narrow.matches&&open;
 document.body.classList.toggle('drawer',drawer);
 get('scrim').hidden=!drawer;
 document.querySelector('main').inert=drawer;
 document.querySelector('header').inert=drawer;
 get('menu').setAttribute('aria-expanded',open);
 if(drawer){revealCurrent();get('hideBooks').focus()}
}
function hideDrawer(){
 if(document.body.classList.contains('drawer')){
  setDrawer(false);
  get('menu').focus({preventScroll:true});
 }
}
function resetDrawer(){
 setDrawer(!narrow.matches&&!document.body.classList.contains('collapsed'));
}
narrow.onchange=resetDrawer;
get('menu').onclick=()=>{
 if(narrow.matches)setDrawer(true);
 else{document.body.classList.toggle('collapsed');resetDrawer();revealCurrent()}
};
get('hideBooks').onclick=get('scrim').onclick=hideDrawer;
resetDrawer();

const search=get('search'),examples=get('examples');
function submit(text){
 if(!text.trim())return;
 examples.hidden=true;
 query.blur();
 go(text.trim());
}
search.onsubmit=e=>{e.preventDefault();submit(query.value)};
query.onfocus=()=>{query.select();examples.hidden=!!query.value};
query.oninput=()=>examples.hidden=!!query.value;
search.onfocusout=e=>{if(!search.contains(e.relatedTarget))examples.hidden=true};
examples.onmousedown=e=>e.preventDefault();
examples.onclick=e=>{if(e.target.tagName==='BUTTON')submit(e.target.textContent)};
document.addEventListener('keydown',e=>{
 if(document.querySelector('dialog[open]'))return;
 if(e.key==='Escape'){hideDrawer();query.blur();return}
 if(e.target.matches('input,select')||e.ctrlKey||e.metaKey||e.altKey||document.body.classList.contains('drawer'))return;
 if(e.key==='/'){e.preventDefault();query.focus()}
 if(e.key==='ArrowLeft')document.querySelector('.prev').click();
 if(e.key==='ArrowRight')document.querySelector('.next').click();
});

const picker=get('picker'),book=get('bookPick'),chapter=get('chapterPick'),from=get('from'),to=get('to');
function fill(select,values,chosen){
 select.replaceChildren(...values.map(n=>new Option(n,n)));
 if(chosen!=null)select.value=String(chosen);
}
let pickID=0;
async function pickVerses(r={}){
 const token=++pickID;
 get('go').disabled=from.disabled=to.disabled=true;
 try{
  const range=await load({book:book.value,chapter:+chapter.value});
  if(token!==pickID)return;
  const values=Array.from({length:range.last-range.first+1},(_,i)=>i+range.first);
  fill(from,values,values.includes(r.from)?r.from:range.first);
  fill(to,values,values.includes(r.to)?r.to:range.last);
  get('go').disabled=from.disabled=to.disabled=false;
 }catch{
  if(token===pickID&&picker.open){picker.close();errorMessage('Couldn’t load this chapter.',()=>get('jump').click(),'Choose a chapter')}
 }
}
get('jump').onclick=()=>{
 const r=passage.first;
 book.value=r.book;
 fill(chapter,chapters(book.value),r.chapter);
 pickVerses(r);
 picker.showModal();
};
book.onchange=()=>{fill(chapter,chapters(book.value));pickVerses()};
chapter.onchange=()=>pickVerses();
from.onchange=()=>{if(+from.value>+to.value)to.value=from.value};
to.onchange=()=>{if(+to.value<+from.value)from.value=to.value};
function jump(withVerses){
 const all=from.selectedIndex===0&&to.selectedIndex===to.length-1;
 const suffix=withVerses&&!all?':'+from.value+(from.value===to.value?'':'-'+to.value):'';
 picker.close();
 go(name(book.value)+' '+chapter.value+suffix);
}
get('pick').onsubmit=e=>{e.preventDefault();jump(true)};
get('full').onclick=()=>jump(false);
for(const button of document.querySelectorAll('.close'))button.onclick=()=>button.closest('dialog').close();

const save=get('save'),saved=get('bookmarks');
const savedItems=stored('oc-saved',[]);
const items=Array.isArray(savedItems)?savedItems.filter(item=>typeof item?.text==='string'&&ntEditions.includes(item.translation)):[];
let toastTimer;
const toast=add(document.body,'div');
toast.id='toast';
toast.hidden=true;
toast.setAttribute('role','status');
function notify(message){
 toast.textContent=message;
 toast.hidden=false;
 clearTimeout(toastTimer);
 toastTimer=setTimeout(()=>toast.hidden=true,2300);
}
function updateBookmark(){
 const active=items.some(item=>item.text===passage.text&&item.translation===version);
 save.setAttribute('aria-pressed',active);
 save.title=active?'Remove bookmark':'Save passage';
 save.setAttribute('aria-label',save.title);
}
function updateItems(){
 if(!remember('oc-saved',items))notify('Bookmarks will last only until you leave this page.');
 updateBookmark();
}
save.onclick=()=>{
 const index=items.findIndex(item=>item.text===passage.text&&item.translation===version);
 if(index<0){
  items.unshift({text:passage.text,translation:version,edition:editionFor(passage.first)});
  notify('Passage saved');
 }else{items.splice(index,1);notify('Bookmark removed')}
 updateItems();
};
function listSaved(){
 const list=get('savedList');
 list.replaceChildren();
 if(!items.length)add(list,'p','Use the bookmark beside Aa to save a chapter or a selection on this device.');
 items.forEach((item,index)=>{
  const row=add(list,'div','','between');
  const a=add(row,'a',item.text);
  a.href=target(item.text,item.translation);
  add(a,'small',titles[item.edition]);
  a.onclick=e=>{
   if(e.metaKey||e.ctrlKey)return;
   e.preventDefault();saved.close();go(item.text,item.translation);
  };
  add(row,'button','Remove').onclick=()=>{
   items.splice(index,1);updateItems();listSaved();
  };
 });
}
get('saved').onclick=()=>{listSaved();saved.showModal()};
get('copy').onclick=async()=>{
 try{await navigator.clipboard.writeText(location.href);notify('Link copied')}
 catch{prompt('Copy this link',location.href)}
};
function credits(){
 const container=get('credits');
 for(const [id,m] of Object.entries(catalog.Metadata)){
  add(container,'h3',m.Title);
  add(container,'p',m.Rights);
  add(container,'a',m.Publisher+' · Edition details').href=m.Notice;
  add(container,'p','USFX · '+m.Source);
  add(container,'p','Source XML SHA-256 · '+m.SHA256);
 }
 const fonts=add(container,'p','Font licenses · ');
 add(fonts,'a','Literata').href='../fonts/literata-OFL.txt';
 fonts.append(' · ');
 add(fonts,'a','Inter').href='../fonts/inter-OFL.txt';
}
async function start(){
 const nav=get('toolbar');
 nav.inert=books.parentNode.inert=search.inert=get('saved').disabled=true;
 try{
  const back=sessionStorage.getItem('oc-calendar');
  if(back&&/^[?#]/.test(back))get('back').href='../'+back;
 }catch{}
 try{
  catalog=await readJSON('books.json');
  order=groups.flatMap(([,codes])=>codes).filter(code=>chapters(code));
  for(const code of order)book.add(new Option(name(code),code));
  credits();
  route();
 }catch{errorMessage('Couldn’t open the Bible.',()=>location.reload())}
}
start();
