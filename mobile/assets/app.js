'use strict';
const by=id=>document.getElementById(id);
const escapeText=value=>String(value).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const today=()=>{const d=new Date();return new Date(d-d.getTimezoneOffset()*60000).toISOString().slice(0,10)};
let entries=[],editing=null,token='',revision=0,activeEmail='',bound='',busy=false;
let localVersion=0;
const notice=s=>by('message').textContent=s;
function applyState(state){
 if ((state.localVersion ?? 0) < localVersion) return;
 entries=state.entries;
 bound=state.owner || '';
 revision=state.revision || 0;
 localVersion=state.localVersion ?? 0;
}
async function desktopRequest(path, data){
 const options=data===undefined ? {} : {method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)};
 const res=await fetch(path,options);
 if(res.status===409) throw Error('Дневник изменился в другой вкладке. Ваши изменения не записаны. Обновите страницу и сравните записи.');
 if(!res.ok) throw Error('Ошибка локального хранилища');
 return res.json();
}
function saveAndroid(state){
 if(!Diary.save(JSON.stringify(state))) throw Error('Не удалось записать SQLite');
 applyState(state);
}
async function changeEntry(before, after){
 if(window.Diary){
  const remaining=entries.filter(w=>w.id!==(before || after).id);
  saveAndroid({entries:after ? [...remaining,after] : remaining, owner:bound, revision});
 }else{
  applyState(await desktopRequest('/local/entry',{before,after,owner:bound}));
 }
}
async function uploadBackup(){
 if(!window.Diary) applyState(await desktopRequest('/local'));
 if(bound && bound!==activeEmail) throw Error('Этот дневник связан с другой учётной записью.');
 const previousOwner=bound, previousRevision=revision, owner=activeEmail;
 const result=await api('/diary','PUT',{revision,entries});
 if(window.Diary) saveAndroid({entries,owner,revision:result.revision});
 else applyState(await desktopRequest('/local/backup',{previousOwner,previousRevision,owner,revision:result.revision}));
 notice('Копия сохранена');
}
async function restoreBackup(){
 if(!confirm('Заменить локальные записи серверной копией?')) return;
 const versionAtConfirmation=localVersion, owner=activeEmail;
 const backup=await api('/diary','GET');
 if(!backup.revision) throw Error('На сервере ещё нет копии.');
 const restored={entries:backup.entries,owner,revision:backup.revision};
 if(window.Diary) saveAndroid(restored);
 else applyState(await desktopRequest('/local',{...restored,localVersion:versionAtConfirmation}));
 openTab('journal');
 notice('Дневник восстановлен');
}
function openTab(tab){for(const s of document.querySelectorAll('main section'))s.hidden=s.id!==tab;
 document.querySelectorAll('nav button').forEach(b=>b.classList.toggle('active',b.dataset.tab===tab));notice('');
 if(tab==='journal')journal();if(tab==='progress')progress();window.scrollTo(0,0)}
function journal(){const filter=by('filter').value.trim().toLowerCase();const sorted=entries.slice().sort((a,b)=>b.date.localeCompare(a.date));
 by('stats').textContent='Тренировок: '+entries.length+' · Подходов: '+entries.reduce((n,w)=>n+w.exercises.reduce((m,e)=>m+e.sets.length,0),0);
 by('list').innerHTML=sorted.filter(w=>w.exercises.some(e=>e.name.toLowerCase().includes(filter))).map(w=>'<article><div class="muted">'+escapeText(w.date)+' · '+Number(w.duration)+' мин</div><h2>'+escapeText(w.note||'Тренировка')+'</h2>'+w.exercises.map(e=>'<p><b>'+escapeText(e.name)+'</b><br>'+e.sets.map(s=>Number(s.reps)+' × '+Number(s.kg)+' кг').join(' · ')+'</p>').join('')+'<div class="actions"><button data-edit="'+escapeText(w.id)+'">Изменить</button><button class="danger" data-delete="'+escapeText(w.id)+'">Удалить</button></div></article>').join('')||'<article>'+ (filter?'Совпадений нет.':'Здесь появится первая тренировка. Нажмите «Записать».')+'</article>'}
function addSet(box,s={reps:10,kg:0}){const row=document.createElement('div');row.className='set';row.innerHTML='<label>Повторения<input class="reps" type="number" min="1" max="1000" required></label><label>Вес, кг<input class="kg" type="number" step=".01" min="0" max="1000" required></label><button type="button" aria-label="Убрать подход">−</button>';row.querySelector('.reps').value=s.reps;row.querySelector('.kg').value=s.kg;row.querySelector('button').onclick=()=>row.remove();box.append(row)}
function addExercise(e={name:'',sets:[{reps:10,kg:0}]}){const el=document.createElement('article');el.className='exercise';el.innerHTML='<label>Упражнение<input class="name" maxlength="100" required placeholder="Название упражнения"></label><div class="sets"></div><div class="actions"><button type="button">＋ Подход</button><button type="button">Убрать упражнение</button></div>';el.querySelector('input').value=e.name;const box=el.querySelector('.sets');e.sets.forEach(s=>addSet(box,s));const btn=el.querySelectorAll('.actions button');btn[0].onclick=()=>addSet(box);btn[1].onclick=()=>el.remove();by('exercises').append(el)}
function editor(w){editing=w||null;by('date').value=w?.date||today();by('duration').value=w?.duration||45;by('note').value=w?.note||'';by('exercises').replaceChildren();if(w)w.exercises.forEach(addExercise);else addExercise();openTab('editor')}
function progress(){const selected=by('movement').value;const names=[...new Set(entries.flatMap(w=>w.exercises.map(e=>e.name)))].sort();by('movement').replaceChildren(...names.map(n=>new Option(n,n)));if(names.includes(selected))by('movement').value=selected;draw()}
function draw(){const name=by('movement').value;const days=Number(by('period').value);const factor=by('unit').value==='кг'?1:2.20462;const points=new Map();
 for(const w of entries){if(days&&(new Date(today())-new Date(w.date))/86400000>=days)continue;for(const e of w.exercises)if(e.name===name)points.set(w.date,Math.max(points.get(w.date)||0,...e.sets.map(s=>s.kg*factor)))}
 const values=[...points].sort((a,b)=>a[0].localeCompare(b[0]));const c=by('chart').getContext('2d');c.clearRect(0,0,640,250);const max=Math.max(1,...values.map(v=>v[1]));c.strokeStyle='#c7d4cb';for(let i=0;i<5;i++){const y=20+i*46;c.beginPath();c.moveTo(60,y);c.lineTo(615,y);c.stroke();c.fillStyle='#35594e';c.font='16px sans-serif';c.fillText(String(Math.round(max*(1-i/4)*10)/10),2,y+5)}
 const t=values.map(v=>Date.parse(v[0]));const xy=values.map((v,i)=>[values.length===1?334:65+540*(t[i]-t[0])/(t[t.length-1]-t[0]),204-184*v[1]/max]);c.strokeStyle='#22705a';c.lineWidth=3;c.beginPath();xy.forEach(([x,y],i)=>i?c.lineTo(x,y):c.moveTo(x,y));c.stroke();for(const [x,y] of xy){c.beginPath();c.arc(x,y,5,0,2*Math.PI);c.fill()}if(values.length){c.fillText(values[0][0],55,239);if(values.length>1)c.fillText(values.at(-1)[0],515,239)}
 by('points').textContent=values.map(([d,v])=>d+' · '+Number(v.toFixed(2))+' '+by('unit').value).join('   /   ')||'Добавьте тренировку с подходом, чтобы увидеть график.'}
document.addEventListener('click',async ev=>{const b=ev.target.closest('button');if(!b)return;if(b.dataset.tab)openTab(b.dataset.tab);if(b.dataset.edit)editor(entries.find(w=>w.id===b.dataset.edit));if(b.dataset.delete&&confirm('Удалить тренировку из дневника?')){try{await changeEntry(entries.find(w=>w.id===b.dataset.delete),null);journal()}catch(e){notice(e.message)}}});
by('new').onclick=()=>editor();by('addEx').onclick=()=>addExercise();by('filter').oninput=journal;for(const id of ['period','unit','movement'])by(id).onchange=draw;
by('form').onsubmit=async ev=>{ev.preventDefault();try{const exercises=Array.from(document.querySelectorAll('.exercise'),el=>({name:el.querySelector('.name').value.trim(),sets:Array.from(el.querySelectorAll('.set'),r=>({reps:Number(r.querySelector('.reps').value),kg:Number(r.querySelector('.kg').value)}))}));if(!exercises.length||exercises.some(e=>!e.name||!e.sets.length))throw Error('Добавьте название упражнения и хотя бы один подход.');const id=editing?.id||Array.from(crypto.getRandomValues(new Uint32Array(4)),x=>x.toString(16)).join('-');const w={id,date:by('date').value,duration:Number(by('duration').value),note:by('note').value.trim(),exercises};await changeEntry(editing,w);openTab('journal')}catch(e){notice(e.message)}};
async function api(path,method,data){const raw=window.Diary?JSON.parse(await new Promise((resolve,reject)=>{window.diaryResult=resolve;Diary.request(path,method,token,JSON.stringify(data||{}))})):await fetch('/api'+path,{method,headers:{'Content-Type':'application/json',Authorization:'Bearer '+token},body:data?JSON.stringify(data):undefined}).then(async r=>({code:r.status,text:await r.text()}));if(raw.code<200||raw.code>=300)throw Error(raw.code===409?'Копия изменилась. Сначала восстановите её.':'Ошибка сервера ('+raw.code+'). Проверьте подключение и данные.');return JSON.parse(raw.text)}
const action=async f=>{if(busy)return;busy=true;try{await f()}catch(e){notice(e.message)}finally{busy=false}};
by('login').onsubmit=ev=>{ev.preventDefault();action(async()=>{const data=await api(ev.submitter===by('register')?'/auth/register':'/auth/login','POST',{email:by('email').value,password:by('password').value});token=data.accessToken;activeEmail=by('email').value.trim().toLowerCase();by('password').value='';by('identity').textContent=activeEmail;by('login').hidden=true;by('session').hidden=false;notice('Вход выполнен')})};
by('upload').onclick=()=>action(uploadBackup);
by('download').onclick=()=>action(restoreBackup);
by('logout').onclick=()=>{token='';activeEmail='';by('session').hidden=true;by('login').hidden=false;notice('Вы вышли')};
async function openDiary(){
 const state=window.Diary ? JSON.parse(Diary.read()) : await desktopRequest('/local');
 applyState(state);
 openTab('journal');
}
openDiary().catch(e=>{notice('Не удалось открыть базу: '+e.message);by('new').disabled=true});
