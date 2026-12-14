const test = require('node:test');
const assert = require('node:assert/strict');
const parse = require('./bible.js');
const bible = {
 Books:{JHN:'John','1JN':'1 John',PSA:'Psalms',LUK:'Luke','1CO':'1 Corinthians',S3Y:'Song of the Three'},
 Chapters:{JHN:[1,2,3,4],'1JN':[1,2],PSA:[1,2],LUK:[1,2,18],'1CO':[1,13],S3Y:[1]}
};
test('mixed chapters, verses, numbered books and abbreviated names',()=>{
 assert.deepEqual(parse('Jn. 3:16–18, 20; 4:1; 1John 1; LUKE18:18-27',bible),[
  {book:'JHN',chapter:3,from:16,to:18},{book:'JHN',chapter:3,from:20,to:20},
  {book:'JHN',chapter:4,from:1,to:1},{book:'1JN',chapter:1,from:null,to:null},
  {book:'LUK',chapter:18,from:18,to:27}
 ]);
 assert.equal(parse('1 Cor 13',bible)[0].book,'1CO');
 assert.equal(parse('Song of the Three 1',bible)[0].book,'S3Y');
});
test('cross-chapter range and entire chapters',()=>{
 assert.deepEqual(parse('John 3:36-4:2; Psalm 1-2',bible),[
  {book:'JHN',chapter:3,from:36,to:null},{book:'JHN',chapter:4,from:null,to:2},
  {book:'PSA',chapter:1,from:null,to:null},{book:'PSA',chapter:2,from:null,to:null}
 ]);
});
test('malformed and reversed ranges never silently change the request',()=>{
 for(const ref of ['John 99','John 1:0','John 3:9-1','John 3:2-2:3','Luke 18;','3:16','Other 1','John 1; Other 2','John 1:3:2'])assert.throws(()=>parse(ref,bible),ref);
});
test('calendar links preserve gaps, chapter changes and edition book names',()=>{
 const books={...bible.Books,'1KI':'3[1] Kings'};
 const text=parse.verseQuery(['# Psalm','PSA.1.1','PSA.1.2','PSA.1.5','PSA.2.1','# History','1KI.1.2'],books);
 assert.equal(text,'Psalms 1:1-2; Psalms 1:5; Psalms 2:1; 3[1] Kings 1:2');
 assert.deepEqual(parse(text,{Books:books,Chapters:{...bible.Chapters,'1KI':[1]}}),[
  {book:'PSA',chapter:1,from:1,to:2},{book:'PSA',chapter:1,from:5,to:5},
  {book:'PSA',chapter:2,from:1,to:1},{book:'1KI',chapter:1,from:2,to:2}
 ]);
});
