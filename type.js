// Run before first paint so moving between the calendar and a reading
// doesn't flash the default font. Storage is optional.
(() => {
 const key='oc-typography';
 const root=document.documentElement;
 const defaults={font:'book',size:0,leading:1.78,theme:'paper',layout:'flow'};
 const options={font:['book','plain'],leading:[1.55,1.78,2],theme:['paper','white','night'],layout:['flow','verses']};
 let settings,menu;
 function restore(){
  settings={...defaults};
  let saved;
  try{saved=JSON.parse(localStorage.getItem(key))}catch{}
  for(const [name,values] of Object.entries(options)){
   if(values.includes(saved?.[name]))settings[name]=saved[name];
  }
  if(Number.isInteger(saved?.size))settings.size=Math.max(-2,Math.min(10,saved.size));
  apply();
 }
 function apply(){
  root.dataset.font=settings.font;
  root.style.setProperty('--size-offset',settings.size+'px');
  root.style.setProperty('--leading',settings.leading);
  if(root.hasAttribute('data-bible')){
   root.dataset.theme=settings.theme;
   root.dataset.layout=settings.layout;
  }
  if(!menu)return;
  for(const b of menu.querySelectorAll('[data-value]')){
   b.setAttribute('aria-pressed',String(settings[b.parentNode.dataset.choice])===b.dataset.value);
  }
  menu.querySelector('output').textContent=Math.round(parseFloat(getComputedStyle(menu.querySelector('output')).fontSize))+'px';
  menu.querySelector('[data-step="-2"]').disabled=settings.size<=-2;
  menu.querySelector('[data-step="2"]').disabled=settings.size>=10;
 }
 restore();
 window.addEventListener('storage',e=>{if(e.key===key)restore()});
 addEventListener('pageshow',restore);
 document.addEventListener('DOMContentLoaded',()=>{
  const trigger=document.querySelector('.typeButton');
  if(!trigger)return;
  menu=document.createElement('dialog');
  menu.id='typography';
  menu.setAttribute('aria-label','Reading settings');
  menu.innerHTML=`
   <div class="typeRow"><strong>Reading settings</strong><button class="typeReset">Reset</button><button class="typeClose" aria-label="Close reading settings">×</button></div>
   <div class="typeRow" data-choice="font"><button data-value="book">Literata</button><button data-value="plain">Inter</button></div>
   <div class="typeRow"><span>Text size</span><button data-step="-2" aria-label="Smaller text">−</button><output></output><button data-step="2" aria-label="Larger text">+</button></div>
   <div class="typeRow" data-choice="leading"><span>Line spacing</span><button data-value="1.55">1.5</button><button data-value="1.78">1.8</button><button data-value="2">2</button></div>`;
  if(root.hasAttribute('data-bible'))menu.innerHTML+=`
   <div class="typeRow" data-choice="theme"><button data-value="paper">Paper</button><button data-value="white">White</button><button data-value="night">Night</button></div>
   <div class="typeRow" data-choice="layout"><span>Layout</span><button data-value="flow">Flow</button><button data-value="verses">Verses</button></div>`;
  document.body.append(menu);
  trigger.setAttribute('aria-haspopup','dialog');
  function position(){
   const r=trigger.getBoundingClientRect();
   menu.style.left=Math.max(8,Math.min(innerWidth-8,r.right)-menu.offsetWidth)+'px';
   menu.style.top=Math.max(8,Math.min(r.bottom+6,innerHeight-menu.offsetHeight-8))+'px';
  }
  trigger.addEventListener('click',()=>{
   menu.showModal();apply();position();
  });
  addEventListener('resize',()=>{if(menu.open){apply();position()}});
  menu.onclick=e=>{
   const button=e.target.closest('button');
   if(!button){
    const r=menu.getBoundingClientRect();
    if(e.clientX<r.left||e.clientX>r.right||e.clientY<r.top||e.clientY>r.bottom)menu.close();
    return;
   }
   if(button.classList.contains('typeClose'))return menu.close();
   if(button.classList.contains('typeReset'))settings={...defaults};
   else if(button.dataset.step)settings.size+=Number(button.dataset.step);
   else{
    const field=button.parentNode.dataset.choice;
    settings[field]=field==='leading'?Number(button.dataset.value):button.dataset.value;
   }
   apply();position();
   try{localStorage.setItem(key,JSON.stringify(settings))}catch{}
  };
 });
})();
