// The reader uses the chapter inventory for the exported editions. This
// parser never rewrites calendar appointments or harmonizes verse numbers.
function bibleReferences(text, {Books, Chapters}) {
 const normalize = s => s.toLowerCase().replace(/[.\s]/g, '');
 const names = new Map();
 for (const [code, name] of Object.entries(Books)) {
  if (!Chapters[code]) continue;
  names.set(normalize(name), code);
  names.set(normalize(code), code);
 }
 const aliases = {
  '1kings':'1KI','2kings':'2KI','3kings':'1KI','4kings':'2KI',
  ps:'PSA',psalm:'PSA',pss:'PSA',songofsolomon:'SNG',wisdom:'WIS',
  mt:'MAT',matt:'MAT',mk:'MRK',lk:'LUK',jn:'JHN',joh:'JHN',
  '1jn':'1JN','2jn':'2JN','3jn':'3JN','1cor':'1CO','2cor':'2CO',
  '1pet':'1PE','2pet':'2PE',phil:'PHP',apocalypse:'REV'
 };
 for (const [alias, code] of Object.entries(aliases)) if (Chapters[code]) names.set(alias, code);
 const ranges = [];
 let book;
 for (const raw of text.replace(/[–—−]/g,'-').split(';')) {
  let part = raw.trim();
  if (!part) throw Error('Enter a reference after each semicolon.');
  if (names.has(normalize(part))) {
   book = names.get(normalize(part));
   part = String(Chapters[book][0]);
  } else if (!/^\d+\s*[:,-]|^\d+$/.test(part)) {
   // Edition titles can contain numbers mid-name, e.g. "3[1] Kings".
   const m = /^(.+?[^\d\s])\s*(\d[\d\s:,-]*)$/.exec(part);
   book = m && names.get(normalize(m[1]));
   if (!book) throw Error('Unknown book in “'+part+'”. Try John 3:16 or 1 Corinthians 13.');
   part = m[2];
  }
  if (!book) throw Error('Start with the name of a book.');
  let last;
  for (const item of part.split(',')) {
   const m = /^(\d+)(?::(\d+))?(?:-(?:(\d+):)?(\d+))?$/.exec(item.replace(/\s/g,''));
   if (!m) throw Error('Check the reference “'+raw.trim()+'”.');
   const continuation = last?.from != null && !m[2];
   const chapter = continuation ? last.chapter : +m[1];
   const from = continuation ? +m[1] : m[2] ? +m[2] : null;
   const end = m[3] ? +m[3] : from == null && m[4] ? +m[4] : chapter;
   const to = from == null ? null : m[4] ? +m[4] : from;
   if (m[3] && from == null || end < chapter || from === 0 || to === 0 || chapter === end && to < from)
    throw Error('Check the range “'+raw.trim()+'”.');
   const chapters = Chapters[book];
   if (!chapters.includes(chapter) || !chapters.includes(end))
    throw Error('Choose a chapter from '+chapters[0]+' to '+chapters.at(-1)+' in '+Books[book]+'.');
   for (const ch of chapters) {
    if (ch < chapter || ch > end) continue;
    last = {book,chapter:ch,from:ch === chapter ? from : null,to:ch === end ? to : null};
    ranges.push(last);
   }
  }
 }
 return ranges;
}
if (typeof module !== 'undefined') module.exports = bibleReferences;

// Preserve the complete lection when following a link from a daily reading.
// A new segment starts at each gap, book change or chapter boundary.
function verseQuery(keys, books) {
 const runs=[];
 for (const key of keys) {
  if (key.startsWith('# ')) continue;
  const [code,chapter,v]=key.split('.');
  const last=runs.at(-1);
  if(last&&last.code===code&&last.chapter===chapter&&last.to+1===+v)last.to=+v;
  else runs.push({code,chapter,from:+v,to:+v});
 }
 return runs.map(r=>books[r.code]+' '+r.chapter+':'+r.from+(r.to===r.from?'':'-'+r.to)).join('; ');
}
if(typeof module!=='undefined')module.exports.verseQuery=verseQuery;
