// A dated diocesan entry, even a blank one, takes precedence over shared rules.
const diocesanFasts={
 'Fast':'Strict','Fast: Strict fast':'Strict','Fast: wine & oil':'Oil and wine',
 'Fast: fish, wine, & oil':'Fish, oil and wine','Fast: dairy, fish, wine, & oil':'No meat',
 'Fast: wine':'Wine only','Fast: wine, oil, & caviar':'Caviar',
 'Fast: total abstinence':'Total abstinence'
};
const serbianFasts={
 'вода':'Strict','риба':'Fish, oil and wine','уље':'Oil and wine','б.мрс':'No meat',
 'вино':'Wine only','сухо.':'Dry foods','✱':'Total abstinence','мрс':''
};
function fastingForDay(day,annual,eastern,daily){
 if(!annual && (day.Serbian.Source || day.Serbian.Fast)){
  return {fastLabel:serbianFasts[day.Serbian.Fast]||'',fastSource:'Serbian calendar'};
 }
 const entry=annual||eastern;
 if(!entry)return {fastLabel:'',fastSource:''};
 const fastSource=annual?'Diocesan calendar':'Eastern America reference';
 let fastLabel=diocesanFasts[entry.fasting]||'';
 // Daily exceptions supplement compatible monthly entries only.
 const note=(!annual||annual===eastern) && daily?.FastException;
 if(note){
  if(fastLabel==='Strict' && note.endsWith('Full abstention from food'))fastLabel='Total abstinence';
  if(fastLabel==='Oil and wine' && note.endsWith('Caviar Allowed'))fastLabel='Caviar';
 }
 return {fastLabel,fastSource};
}
if(typeof module!=='undefined')module.exports=fastingForDay;
