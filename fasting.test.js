const test = require('node:test');
const assert = require('node:assert/strict');
const fastingForDay = require('./fasting.js');
const east = require('./data/calendar/eastern-america/2027.json');
const daily = require('./data/calendar/eastern-america/daily/2027-04.json');
const shared = require('./data/calendar/readings/2027.json');

test('Eastern America uses its own dated exceptions and monthly rules',()=>{
 for(const [date,label] of Object.entries({
  '2027-03-08':'No meat','2027-03-16':'Strict','2027-04-24':'Caviar',
  '2027-04-30':'Total abstinence','2027-05-01':'Oil and wine','2027-09-27':'Oil and wine'
 })){
  assert.equal(fastingForDay(shared[date],east[date],east[date],daily[date]).fastLabel,label,date);
 }
});
test('Serbian symbols remain distinct from Eastern America and Orthocal',()=>{
 for(const [date,label] of Object.entries({
  '2027-03-08':'No meat','2027-03-16':'Total abstinence','2027-04-24':'Oil and wine',
  '2027-04-30':'Total abstinence','2027-05-01':'Strict','2027-09-27':'Dry foods'
 })){
  assert.equal(fastingForDay(shared[date],null,east[date],daily[date]).fastLabel,label,date);
 }
 assert.equal(fastingForDay({Serbian:{Fast:'вино'}}).fastLabel,'Wine only');
});
test('blank entries stay blank and Orthocal never supplies a fasting default',()=>{
 const day={Serbian:{},Orthocal:{fast_level_desc:'Fast',fast_exception_desc:'Wine is Allowed'}};
 assert.equal(fastingForDay(day).fastLabel,'');
 assert.deepEqual(fastingForDay(day,null,{fasting:'Fast: fish, wine, & oil'}),{
  fastLabel:'Fish, oil and wine',fastSource:'Eastern America reference'
 });
 for(const fasting of [null,'Fast free']){
  assert.equal(fastingForDay(shared['2027-04-30'],{fasting}).fastLabel,'');
 }
});
