const state = {
  token: localStorage.getItem('family_token') || '',
  view: 'today',
  family: null,
  members: [],
  relationships: [],
  dynamics: [],
  preference: null,
  topic: null,
  responses: [],
  stats: null,
  book: null,
  reviews: [],
  pulse: null,
  plan: null,
  insights: [],
  events: [],
  guide: null,
  comparison: null,
  readiness: null,
  participation: null,
  curation: null,
  rhythm: null,
  loading: false,
  error: '',
};

const app = document.querySelector('#app');
const esc = (value = '') => String(value).replace(/[&<>'"]/g, (char) => ({
  '&': '&amp;', '<': '&lt;', '>': '&gt;', "'": '&#39;', '"': '&quot;',
}[char]));
const val = (id) => document.getElementById(id)?.value || '';
const today = () => new Date().toISOString().slice(0, 10);

async function api(path, options = {}) {
  const headers = options.body instanceof FormData
    ? { ...(options.headers || {}) }
    : { 'Content-Type': 'application/json', ...(options.headers || {}) };
  if (state.token) headers.Authorization = `Bearer ${state.token}`;
  const response = await fetch(path, { ...options, headers });
  if (!response.ok) {
    let body = {};
    try { body = await response.json(); } catch (_) { /* response has no JSON body */ }
    const message = body.error?.message || body.error || `请求失败（${response.status}）`;
    throw new Error(message);
  }
  if (response.headers.get('content-type')?.includes('application/pdf')) return response.blob();
  return response.json();
}

function toast(text) {
  const node = document.createElement('div');
  node.className = 'toast';
  node.textContent = text;
  document.body.appendChild(node);
  setTimeout(() => node.remove(), 2800);
}

function shell(content) {
  const nav = [
    ['today', '今日话题'], ['family', '家庭档案'], ['history', '话题回顾'],
    ['book', '年度回忆册'], ['stats', '参与统计'], ['studio', '对话洞察'], ['analysis', '家庭分析'],
  ];
  return `<div class="shell">
    <header class="topbar">
      <div class="brand"><div class="brand-mark">家</div><div>
        <h1>家常 · 对话编排台</h1>
        <p>${state.family ? esc(state.family.name) : '把普通的一餐，变成可以记住的一餐'}</p>
      </div></div>
      ${state.token ? `<nav class="nav">${nav.map(([key, label]) => `<button class="${state.view === key ? 'active' : ''}" onclick="go('${key}')">${label}</button>`).join('')}<button onclick="logout()">退出</button></nav>` : ''}
    </header>
    ${state.error ? `<div class="error">${esc(state.error)}<button onclick="clearError()">×</button></div>` : ''}
    ${content}
  </div>`;
}

function render() {
  if (!state.token) {
    app.innerHTML = loginView();
    return;
  }
  if (!state.family) {
    app.innerHTML = shell(onboardingView());
    return;
  }
  const views = { today: todayView, family: familyView, history: historyView, book: bookView, stats: statsView, studio: studioView, analysis: analysisView };
  app.innerHTML = shell((views[state.view] || todayView)());
}

function loginView() {
  return `<main class="card login" data-view="login">
    <div class="eyebrow">FAMILY DIALOGUE</div><h2>先让这张餐桌认识你</h2>
    <p class="muted">登录后，家人的话题、回答和年度回忆都会保存在你的家庭空间里。</p>
    <div class="form"><label>邮箱<input id="email" type="email" placeholder="you@example.com"></label>
    <label>称呼（注册时填写）<input id="name" placeholder="比如：小林"></label>
    <label>密码<input id="password" type="password" placeholder="至少 6 位"></label>
    <div class="actions"><button class="primary" onclick="login()">登录</button><button class="secondary" onclick="register()">注册新家庭</button></div>
    <div id="auth-msg" class="muted"></div></div>
  </main>`;
}

async function login() {
  try {
    const result = await api('/api/v1/auth/login', { method: 'POST', body: JSON.stringify({ email: val('email'), password: val('password') }) });
    state.token = result.token;
    localStorage.setItem('family_token', state.token);
    await boot();
  } catch (error) { message('auth-msg', error.message); }
}

async function register() {
  try {
    const result = await api('/api/v1/auth/register', { method: 'POST', body: JSON.stringify({ email: val('email'), name: val('name') || '家庭发起人', password: val('password') }) });
    const loginResult = await api('/api/v1/auth/login', { method: 'POST', body: JSON.stringify({ email: val('email'), password: val('password') }) });
    state.token = loginResult.token;
    localStorage.setItem('family_token', state.token);
    toast(`欢迎你，${result.user.name}`);
    await boot();
  } catch (error) { message('auth-msg', error.message); }
}

function onboardingView() {
  return `<main class="card login" data-view="onboarding"><div class="eyebrow">FIRST SUPPER</div>
    <h2>给这个家庭起个名字</h2><p class="muted">可以叫“周日晚餐”“老地方”，也可以就是你们家的姓。</p>
    <div class="form"><label>家庭名称<input id="family-name" placeholder="比如：我们家"></label>
    <label>一句家庭口头禅<textarea id="family-motto" placeholder="比如：先吃饭，慢慢说"></textarea></label>
    <button class="primary" onclick="createFamily()">创建家庭空间</button></div></main>`;
}

async function createFamily() {
  try {
    await api('/api/v1/family', { method: 'POST', body: JSON.stringify({ name: val('family-name'), motto: val('family-motto') }) });
    await loadAll();
    toast('家庭空间已创建');
  } catch (error) { showError(error.message); }
}

function todayView() {
  const topic = state.topic;
  const guide = state.guide;
  return `<section class="grid" data-view="today"><div class="card hero-card">
    <div class="eyebrow">TODAY · ${topic ? esc(topic.date_key) : '还没有话题'}</div>
    ${topic ? `<span class="pill">${esc(topic.theme)}</span><span class="pill">${['', '轻松', '温暖', '深入'][topic.sensitivity] || '温暖'}</span>
      <h2 class="topic-title">${esc(topic.title)}</h2><p class="muted">${esc(topic.background)}</p>
      <p class="prompt">${esc(topic.prompt)}</p><div class="quote">${(topic.directions || []).map((item) => `<div>· ${esc(item)}</div>`).join('')}</div>
      <div class="actions" style="margin-top:18px"><button class="primary" onclick="generateTopic()">换一道（遵守冷却规则）</button><button class="secondary" onclick="go('history')">回顾旧话题</button></div>`
      : '<div class="empty">今天的餐桌还在等一道问题……</div>'}
  </div><div class="stack"><div class="card" data-view="guide"><div class="eyebrow">TABLE GUIDE</div><h3>不冷场的走法</h3>
    ${guide ? `<p>${esc(guide.opening)}</p><div class="list">${(guide.follow_ups || []).map((item) => `<div class="list-item">${esc(item)}</div>`).join('')}</div><p class="muted">${esc(guide.pause_advice)}</p>` : '<div class="empty">正在为这道题安排开场顺序……</div>'}</div>
    <div class="card" data-view="pulse"><div class="row"><div><div class="eyebrow">FAMILY PULSE</div><h3>最近的家庭脉搏</h3></div><button class="ghost" onclick="loadPulse()">刷新</button></div>
    ${pulseSummary()}</div></div></section>
    <section class="card" style="margin-top:18px" data-view="responses"><div class="row"><div><div class="eyebrow">ANSWER CIRCLE</div><h2>谁已经说了，谁还在想</h2></div><button class="ghost" onclick="loadToday()">刷新回答</button></div>${responsePanel()}</section>`;
}

function pulseSummary() {
  if (!state.pulse) return '<div class="empty">点击刷新，看看最近 30 天的参与变化。</div>';
  const quiet = (state.pulse.quiet_members || []).filter((item) => item.needs_invitation);
  return `<div class="stats compact"><div class="stat"><span class="muted">近${state.pulse.window_days}天话题</span><strong>${state.pulse.topic_count}</strong></div><div class="stat"><span class="muted">确认回答</span><strong>${state.pulse.confirmed_responses}</strong></div></div><p class="muted">${esc(state.pulse.gentle_suggestion)}</p>${quiet.length ? `<div class="notice">可以温和邀请：${quiet.map((item) => esc(item.member_name)).join('、')}</div>` : '<div class="success">目前每个人都有留下声音。</div>'}`;
}

function responsePanel() {
  const responsesByMember = new Map(state.responses.map((response) => [response.member_id, response]));
  const cards = state.members.map((member) => {
    const response = responsesByMember.get(member.id);
    return `<div class="member"><div><strong>${esc(member.call_name || member.name)}</strong><p class="muted">${response ? esc(response.text || '已上传语音') : '还没有回答'}</p></div>
      ${response ? `<span class="pill">第 ${response.version} 版 <button class="link danger" onclick="withdraw('${response.id}')">撤回</button></span>` : `<button class="secondary" onclick="focusAnswer('${member.id}')">邀请回答</button>`}</div>`;
  }).join('');
  return `<div class="list">${cards || '<div class="empty">先在家庭档案中添加成员。</div>'}</div><div class="answer-box"><h3>记录一条回答</h3><div class="form"><label>回答人<select id="answer-member">${state.members.map((member) => `<option value="${member.id}">${esc(member.call_name || member.name)}</option>`).join('')}</select></label><label>文字回答<textarea id="answer-text" placeholder="从一个具体画面开始……"></textarea></label><div class="actions"><button class="primary" onclick="submitResponse()">保存文字回答</button><button class="secondary" onclick="recordAudio()">录一段语音</button></div><div id="audio-status" class="muted"></div></div></div>`;
}

function familyView() {
  const family = state.family || {};
  const preference = state.preference || {};
  return `<section class="two" data-view="family"><div class="card"><div class="eyebrow">FAMILY PROFILE</div><h2>家庭档案</h2>
    <div class="form"><label>家庭名称<input id="edit-family-name" value="${esc(family.name)}"></label><label>口头禅<textarea id="edit-family-motto">${esc(family.motto)}</textarea></label><button class="primary" onclick="saveFamily()">保存家庭信息</button></div>
    <hr><h3>成员与称呼</h3><div class="list">${state.members.map((member) => `<div class="member"><div><strong>${esc(member.call_name || member.name)}</strong><p class="muted">${esc(member.role)} · ${member.age}岁 · ${esc(member.occupation || '未填写职业')}</p><small>${esc((member.traits || []).join('、'))}</small></div><button class="ghost danger" onclick="removeMember('${member.id}')">移除</button></div>`).join('') || '<div class="empty">添加第一位成员，让话题开始懂你们。</div>'}</div>
    <div class="form add-member"><h3>添加家庭成员</h3><div class="two"><input id="member-name" placeholder="姓名"><input id="member-call" placeholder="称呼"></div><div class="two"><input id="member-role" placeholder="家庭角色"><input id="member-age" type="number" min="0" placeholder="年龄"></div><div class="two"><input id="member-job" placeholder="职业"><input id="member-generation" type="number" value="2" placeholder="代际（1/2/3）"></div><input id="member-traits" placeholder="性格关键词，用逗号分隔"><button class="secondary" onclick="addMember()">添加成员</button></div>
  </div><div class="stack"><div class="card"><div class="eyebrow">BOUNDARIES</div><h2>对话边界</h2><div class="form"><label>对话语气<select id="pref-tone"><option ${preference.tone === '温暖自然' ? 'selected' : ''}>温暖自然</option><option ${preference.tone === '轻松幽默' ? 'selected' : ''}>轻松幽默</option><option ${preference.tone === '安静深入' ? 'selected' : ''}>安静深入</option></select></label><label>最高敏感度<select id="pref-sensitivity">${[1, 2, 3].map((n) => `<option value="${n}" ${preference.max_sensitivity === n ? 'selected' : ''}>${n} · ${['', '轻松', '温暖', '深入'][n]}</option>`).join('')}</select></label><label>主题冷却天数<input id="pref-cooldown" type="number" min="1" max="365" value="${preference.cooldown_days || 30}"></label><label>禁忌主题<input id="pref-forbidden" value="${esc((preference.forbidden_topics || []).join('、'))}" placeholder="政治、宗教、敏感往事"></label><button class="primary" onclick="savePreference()">保存边界设置</button></div></div>
    <div class="card"><div class="eyebrow">RECENT CHANGES</div><h2>家庭动态</h2><div class="list">${state.dynamics.map((dynamic) => `<div class="list-item"><strong>${esc(dynamic.title)}</strong><p class="muted">${esc(dynamic.detail)}</p><small>${esc(dynamic.occurred_on || '')}</small></div>`).join('') || '<div class="empty">记录换工作、搬家、新成员或一个小计划。</div>'}</div><div class="form"><input id="dynamic-title" placeholder="动态标题"><textarea id="dynamic-detail" placeholder="发生了什么？"></textarea><button class="secondary" onclick="addDynamic()">记录一条动态</button></div></div></div></section>`;
}

function historyView() {
  return `<section class="two" data-view="history"><div class="card"><div class="row"><div><div class="eyebrow">REVISIT</div><h2>适合重新聊的话题</h2></div><button class="ghost" onclick="loadReviews()">刷新</button></div><div class="list">${state.reviews.map((review) => `<div class="list-item"><div class="row"><strong>${esc(review.topic.title)}</strong><span class="pill">${review.answer_count} 条回答</span></div><p class="muted">${esc(review.reason)}</p><div class="actions"><button class="secondary" onclick="reopenTopic('${review.topic.id}')">重新讨论</button><button class="ghost" onclick="compareTopic('${review.topic.id}')">比较回答</button></div></div>`).join('') || '<div class="empty">冷却窗口结束后，这里会出现适合重开的旧话题。</div>'}</div></div><div class="card"><div class="eyebrow">COMPARISON</div><h2>同主题的时间差</h2>${comparisonPanel()}</div></section>`;
}

function comparisonPanel() {
  if (!state.comparison) return '<div class="empty">在左侧选择一个话题，看看家人回答如何随时间变化。</div>';
  return `<p class="muted">${esc(state.comparison.contrast)}</p><div class="list">${(state.comparison.snapshots || []).map((row) => `<div class="quote"><strong>${row.year} · ${esc(row.member_name || '家庭成员')}</strong><br>${esc(row.quote)}<small class="muted">${esc(row.topic_title)}</small></div>`).join('')}</div>`;
}

function bookView() {
  return `<section class="two" data-view="book"><div class="card"><div class="eyebrow">ANNUAL ORAL HISTORY</div><h2>年度回忆册</h2><p class="muted">只收录确认回答，并为每条精选保留原始话题和回答来源。</p><div class="actions"><button class="primary" onclick="generateBook()">生成${new Date().getFullYear()}年度册</button><button class="secondary" onclick="downloadBook()">导出 PDF</button></div>${state.book ? `<div class="quote" style="margin-top:18px">${esc(state.book.introduction)}</div><p>关键词：${(state.book.keywords || []).map((item) => `<span class="pill">${esc(item)}</span>`).join('')}</p>` : '<div class="empty" style="margin-top:18px">生成后会出现月份精选和金句。</div>'}</div><div class="card"><div class="eyebrow">SOURCE TRACE</div><h2>来源可追溯</h2>${state.book ? `<div class="markdown">${esc(state.book.markdown || '')}</div>` : '<div class="empty">还没有年度册。</div>'}</div></section>`;
}

function statsView() {
  const stats = state.stats || {};
  const values = Object.values(stats.participation || {});
  const max = Math.max(1, ...values);
  return `<section class="card" data-view="stats"><div class="eyebrow">PARTICIPATION</div><h2>你们家的对话温度</h2><div class="stats"><div class="stat"><span class="muted">话题总数</span><strong>${stats.topic_count || 0}</strong></div><div class="stat"><span class="muted">有回答的话题</span><strong>${stats.answered_topic_count || 0}</strong></div><div class="stat"><span class="muted">确认回答</span><strong>${stats.response_count || 0}</strong></div><div class="stat"><span class="muted">活跃月份</span><strong>${Object.keys(stats.month_counts || {}).length}</strong></div></div></section><section class="two" style="margin-top:18px"><div class="card"><div class="eyebrow">MEMBERS</div><h2>每个人的参与</h2><div class="list">${state.members.map((member) => { const count = stats.participation?.[member.id] || 0; return `<div><div class="row"><strong>${esc(member.call_name || member.name)}</strong><span>${count} 次</span></div><div class="bar"><i style="width:${Math.round(count / max * 100)}%"></i></div></div>`; }).join('') || '<div class="empty">加入成员后，这里会显示参与度。</div>'}</div></div><div class="card"><div class="eyebrow">THEMES</div><h2>聊过什么</h2><div class="list">${Object.entries(stats.theme_counts || {}).map(([theme, count]) => `<div class="row"><span>${esc(theme)}</span><span class="pill">${count}</span></div>`).join('') || '<div class="empty">还没有主题统计。</div>'}</div></div></section>`;
}

function studioView() {
  return `<section class="grid" data-view="studio"><div class="stack"><div class="card"><div class="row"><div><div class="eyebrow">INSIGHTS</div><h2>对话洞察</h2></div><button class="primary" onclick="refreshInsight()">刷新洞察</button></div><div class="list">${state.insights.map((item) => `<div class="list-item"><div class="row"><strong>${esc(item.title)}</strong><span class="pill">${Math.round((item.confidence || 0) * 100)}% 把握</span></div><p>${esc(item.summary)}</p><p class="muted">下一步：${esc(item.action)}</p></div>`).join('') || '<div class="empty">正在等待足够的对话样本。</div>'}</div></div><div class="card"><div class="row"><div><div class="eyebrow">SEVEN-DAY PLAN</div><h2>七日对话计划</h2></div><button class="secondary" onclick="generatePlan()">生成计划</button></div>${planPanel()}</div></div><div class="card"><div class="row"><div><div class="eyebrow">EVENT STREAM</div><h2>最近发生了什么</h2></div><button class="ghost" onclick="loadEvents()">刷新</button></div><div class="timeline">${state.events.map((event) => `<div class="timeline-item"><span class="dot"></span><div><strong>${esc(event.kind)}</strong><p class="muted">${esc(event.payload?.title || event.resource_type)} · ${new Date(event.occurred_at).toLocaleString('zh-CN')}</p></div></div>`).join('') || '<div class="empty">家庭活动会按时间出现在这里。</div>'}</div></div></section>`;
}


function analysisView() {
  const readiness = state.readiness;
  const matrix = state.participation;
  const curation = state.curation;
  const rhythm = state.rhythm;
  return `<section class="grid" data-view="analysis">
    <div class="stack">
      <div class="card">
        <div class="row"><div><div class="eyebrow">READINESS</div><h2>家庭对话准备度</h2></div><button class="primary" onclick="loadAnalysis()">重新分析</button></div>
        ${readiness ? `<div class="stats compact"><div class="stat"><span class="muted">综合分数</span><strong>${readiness.score}</strong></div><div class="stat"><span class="muted">当前阶段</span><strong>${esc(readiness.stage)}</strong></div></div>
          <div class="list readiness-list">${(readiness.dimensions || []).map((item) => `<div class="list-item"><div class="row"><strong>${esc(item.name)}</strong><span class="pill">${item.score} / 100 · 权重 ${item.weight}</span></div><div class="bar"><i style="width:${item.score}%"></i></div><p>${esc(item.explanation)}</p><small class="muted">${(item.evidence || []).map(esc).join(' · ') || '还没有可用证据'}</small></div>`).join('')}</div>
          ${readiness.missing_pieces?.length ? `<div class="notice">还可以补齐：${readiness.missing_pieces.map(esc).join('、')}</div>` : '<div class="success">对话上下文已经足够完整，可以进入持续编排。</div>'}
          <h3>下一步</h3><div class="list">${(readiness.recommended_steps || []).map((step) => `<div class="list-item"><div class="row"><strong>${esc(step.title)}</strong><span class="pill">${esc(step.priority)}</span></div><p>${esc(step.reason)}</p><small>${esc(step.action)}</small></div>`).join('')}</div>` : '<div class="empty">点击“重新分析”，系统会检查成员、边界、动态和回答样本。</div>'}
      </div>
      <div class="card">
        <div class="row"><div><div class="eyebrow">RHYTHM</div><h2>家庭对话节律</h2></div><button class="ghost" onclick="loadRhythm()">刷新节律</button></div>
        ${rhythm ? `<p class="muted">${esc(rhythm.recommendation)}</p><div class="stats compact"><div class="stat"><span class="muted">${rhythm.window_days} 天稳定度</span><strong>${Math.round((rhythm.consistency || 0) * 100)}%</strong></div><div class="stat"><span class="muted">活跃日</span><strong>${(rhythm.daily || []).filter((day) => day.intensity > 0).length}</strong></div></div><div class="rhythm-grid">${(rhythm.daily || []).slice(-14).map((day) => `<div class="rhythm-day" title="${esc(day.date_key)}"><span>${esc(day.label)}</span><i style="height:${Math.min(100, Math.round(day.intensity * 18))}%"></i><small>${day.answers}答</small></div>`).join('')}</div>` : '<div class="empty">还没有节律数据。</div>'}
      </div>
    </div>
    <div class="stack">
      <div class="card">
        <div class="row"><div><div class="eyebrow">PARTICIPATION MATRIX</div><h2>谁已经留下声音</h2></div><button class="secondary" onclick="loadParticipation()">刷新矩阵</button></div>
        ${matrix ? `<div class="stats compact"><div class="stat"><span class="muted">整体覆盖</span><strong>${Math.round((matrix.coverage || 0) * 100)}%</strong></div><div class="stat"><span class="muted">观察话题</span><strong>${(matrix.topics || []).length}</strong></div></div><div class="list">${(matrix.members || []).map((member) => `<div class="list-item"><div class="row"><strong>${esc(member.name)}</strong><span class="pill">${Math.round((member.coverage || 0) * 100)}%</span></div><p class="muted">${esc(member.voice)} · ${member.answer_count} 次回答</p><div class="bar"><i style="width:${Math.min(100, Math.round((member.coverage || 0) * 100))}%"></i></div></div>`).join('') || '<div class="empty">添加成员后，矩阵会显示每个人的覆盖情况。</div>'}</div>` : '<div class="empty">点击“刷新矩阵”，查看成员 × 话题的参与覆盖。</div>'}
      </div>
      <div class="card">
        <div class="row"><div><div class="eyebrow">GENTLE INVITATIONS</div><h2>下一句邀请谁</h2></div><button class="ghost" onclick="loadInvitations()">只看建议</button></div>
        <div class="list">${(matrix?.invitation_plan || []).map((item) => `<div class="list-item"><div class="row"><strong>${esc(item.member)}</strong><span class="pill">优先级 ${item.priority}</span></div><p>${esc(item.message)}</p><small class="muted">${esc(item.reason)}</small></div>`).join('') || '<div class="empty">当前没有待邀请成员，或者还没有生成矩阵。</div>'}</div>
      </div>
      <div class="card">
        <div class="row"><div><div class="eyebrow">EDITORIAL LENS</div><h2>年度回忆策展</h2></div><button class="ghost" onclick="loadCuration()">生成策展视图</button></div>
        ${curation ? `<p class="muted">${esc(curation.editorial_note)}</p><div class="list">${(curation.theme_arc || []).slice(0, 5).map((item) => `<div class="row"><span>${esc(item.theme)} · ${esc(item.direction)}</span><span class="pill">${item.count} 次</span></div>`).join('') || '<div class="empty">这一年还没有主题回声。</div>'}</div><div class="notice">${(curation.member_quotes || []).map((member) => `${esc(member.member_name)}：${esc(member.signature)}`).join(' · ')}</div>` : '<div class="empty">生成后会从月份、成员声音和主题回声三个角度整理年度册。</div>'}
      </div>
    </div>
  </section>`;
}

function planPanel() {
  if (!state.plan) return '<div class="empty">生成后会按敏感度和家庭成员覆盖安排七天入口。</div>';
  return `<div class="list">${(state.plan.steps || []).map((step) => `<div class="list-item"><div class="row"><strong>第 ${step.day_offset + 1} 天 · ${esc(step.theme)}</strong><span class="pill">敏感度 ${step.sensitivity}</span></div><p>${esc(step.prompt)}</p><small class="muted">参与：${(step.participants || []).map(esc).join('、')} · ${esc(step.reason)}</small></div>`).join('')}</div><div class="notice">${(state.plan.guardrails || []).map(esc).join(' · ')}</div>`;
}


async function loadAnalysis() {
  setBusy(true);
  try {
    const [readiness, participation, rhythm, curation] = await Promise.all([
      api('/api/v1/readiness'), api('/api/v1/participation/matrix'), api('/api/v1/rhythm?days=30'), api('/api/v1/annual-book/curation'),
    ]);
    state.readiness = readiness.readiness;
    state.participation = participation.matrix;
    state.rhythm = rhythm.rhythm;
    state.curation = curation.curation;
    render();
  } catch (error) { showError(error.message); } finally { setBusy(false); }
}

async function loadParticipation() {
  try { const result = await api('/api/v1/participation/matrix'); state.participation = result.matrix; render(); } catch (error) { showError(error.message); }
}

async function loadInvitations() {
  try { const result = await api('/api/v1/participation/invitations'); if (!state.participation) state.participation = {}; state.participation.invitation_plan = result.invitations || []; render(); } catch (error) { showError(error.message); }
}

async function loadCuration() {
  try { const result = await api('/api/v1/annual-book/curation'); state.curation = result.curation; render(); } catch (error) { showError(error.message); }
}

async function loadRhythm() {
  try { const result = await api('/api/v1/rhythm?days=30'); state.rhythm = result.rhythm; render(); } catch (error) { showError(error.message); }
}

async function loadToday() {
  const result = await api('/api/v1/topics/today');
  state.topic = result.topic;
  state.responses = result.responses || [];
  state.guide = state.topic ? (await api(`/api/v1/topics/${state.topic.id}/guide`)).guide : null;
  render();
}

async function generateTopic() {
  setBusy(true);
  try { await api('/api/v1/topics/generate', { method: 'POST', body: '{}' }); await loadToday(); toast('已按家庭边界重新编排'); }
  catch (error) { showError(error.message); } finally { setBusy(false); }
}

async function submitResponse() {
  if (!state.topic) return;
  try {
    const result = await api(`/api/v1/topics/${state.topic.id}/responses`, { method: 'POST', body: JSON.stringify({ member_id: val('answer-member'), text: val('answer-text') }) });
    state.responses = [...state.responses.filter((item) => item.member_id !== result.response.member_id), result.response];
    render(); toast('回答已保存');
  } catch (error) { showError(error.message); }
}

async function recordAudio() {
  const status = document.querySelector('#audio-status');
  const memberID = val('answer-member');
  if (!memberID) { status.textContent = '请先选择回答人。'; return; }
  if (!navigator.mediaDevices?.getUserMedia || !window.MediaRecorder) { status.textContent = '当前浏览器不支持录音，请使用文字回答。'; return; }
  try {
    status.textContent = '正在请求麦克风……';
    const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
    const recorder = new MediaRecorder(stream);
    const chunks = [];
    recorder.ondataavailable = (event) => chunks.push(event.data);
    recorder.onstop = async () => {
      stream.getTracks().forEach((track) => track.stop());
      const blob = new Blob(chunks, { type: recorder.mimeType || 'audio/webm' });
      const form = new FormData();
      form.append('member_id', memberID);
      form.append('audio', blob, 'family-answer.webm');
      try { await api(`/api/v1/topics/${state.topic.id}/audio`, { method: 'POST', body: form }); status.textContent = '语音已上传，后台正在处理转写。'; await loadToday(); toast('语音回答已进入任务队列'); }
      catch (error) { status.textContent = error.message; }
    };
    recorder.start();
    status.textContent = '录音中……点击停止录音完成';
    const stop = document.createElement('button'); stop.className = 'secondary'; stop.textContent = '停止录音';
    stop.onclick = () => { if (recorder.state !== 'inactive') recorder.stop(); stop.remove(); };
    status.appendChild(stop);
  } catch (error) { status.textContent = `麦克风不可用：${error.message}`; }
}

async function loadReviews() { try { const result = await api('/api/v1/topics/review'); state.reviews = result.reviews || []; render(); } catch (error) { showError(error.message); } }
async function reopenTopic(id) { try { await api(`/api/v1/topics/${id}/reopen`, { method: 'POST' }); await loadToday(); go('today'); toast('旧话题已重新放回餐桌'); } catch (error) { showError(error.message); } }
async function compareTopic(id) { try { const result = await api(`/api/v1/topics/${id}/compare`); state.comparison = result.comparison; render(); } catch (error) { showError(error.message); } }
async function loadPulse() { try { const result = await api('/api/v1/pulse?days=30'); state.pulse = result.pulse; render(); } catch (error) { showError(error.message); } }
async function loadEvents() { try { const result = await api('/api/v1/events?limit=30'); state.events = result.events || []; render(); } catch (error) { showError(error.message); } }
async function generatePlan() { try { const result = await api('/api/v1/plan/generate', { method: 'POST', body: JSON.stringify({ days: 7, start: today() }) }); state.plan = result.plan; render(); toast('七日计划已生成'); } catch (error) { showError(error.message); } }
async function refreshInsight() { try { const result = await api('/api/v1/insights/refresh', { method: 'POST', body: '{}' }); state.insights = [result.insight, ...state.insights]; render(); toast('洞察已刷新'); } catch (error) { showError(error.message); } }
async function generateBook() { try { const result = await api('/api/v1/annual-book/generate', { method: 'POST', body: '{}' }); state.book = result.book; render(); toast('年度回忆册已生成'); } catch (error) { showError(error.message); } }
async function downloadBook() { try { const blob = await api('/api/v1/annual-book/export'); const url = URL.createObjectURL(blob); const link = document.createElement('a'); link.href = url; link.download = '家庭年度对话录.pdf'; link.click(); URL.revokeObjectURL(url); } catch (error) { showError(error.message); } }

async function saveFamily() { try { await api('/api/v1/family', { method: 'PUT', body: JSON.stringify({ name: val('edit-family-name'), motto: val('edit-family-motto') }) }); await loadAll(); toast('家庭档案已更新'); } catch (error) { showError(error.message); } }
async function addMember() { try { await api('/api/v1/family/members', { method: 'POST', body: JSON.stringify({ name: val('member-name'), call_name: val('member-call'), role: val('member-role'), age: Number(val('member-age') || 0), occupation: val('member-job'), generation: Number(val('member-generation') || 2), traits: val('member-traits').split(/[,，]/).map((item) => item.trim()).filter(Boolean) }) }); await loadAll(); toast('成员已加入家庭档案'); } catch (error) { showError(error.message); } }
async function removeMember(id) { if (!confirm('确定要将这位成员从当前家庭中移除吗？')) return; try { await api(`/api/v1/family/members/${id}`, { method: 'DELETE' }); await loadAll(); toast('成员已移除'); } catch (error) { showError(error.message); } }
async function savePreference() { try { await api('/api/v1/family/preferences', { method: 'PUT', body: JSON.stringify({ tone: val('pref-tone'), max_sensitivity: Number(val('pref-sensitivity')), cooldown_days: Number(val('pref-cooldown')), daily_enabled: true, safe_topics: [], forbidden_topics: val('pref-forbidden').split(/[、,，]/).map((item) => item.trim()).filter(Boolean) }) }); await loadAll(); toast('对话边界已保存'); } catch (error) { showError(error.message); } }
async function addDynamic() { try { await api('/api/v1/family/dynamics', { method: 'POST', body: JSON.stringify({ title: val('dynamic-title'), detail: val('dynamic-detail'), occurred_on: today() }) }); await loadAll(); toast('家庭动态已记录'); } catch (error) { showError(error.message); } }

async function loadAll() {
  const result = await api('/api/v1/family');
  state.family = result.family; state.members = result.members || []; state.relationships = result.relationships || [];
  state.dynamics = result.dynamics || []; state.preference = result.preference || null;
  await loadToday();
  const [statsResult, pulseResult, insightResult, planResult, eventsResult, readinessResult, participationResult, rhythmResult, curationResult] = await Promise.allSettled([
    api('/api/v1/stats'), api('/api/v1/pulse?days=30'), api('/api/v1/insights'), api('/api/v1/plan'), api('/api/v1/events?limit=30'),
    api('/api/v1/readiness'), api('/api/v1/participation/matrix'), api('/api/v1/rhythm?days=30'), api('/api/v1/annual-book/curation'),
  ]);
  if (statsResult.status === 'fulfilled') state.stats = statsResult.value.stats;
  if (pulseResult.status === 'fulfilled') state.pulse = pulseResult.value.pulse;
  if (insightResult.status === 'fulfilled') state.insights = insightResult.value.insights || [];
  if (planResult.status === 'fulfilled') state.plan = planResult.value.plan;
  if (readinessResult.status === 'fulfilled') state.readiness = readinessResult.value.readiness;
  if (participationResult.status === 'fulfilled') state.participation = participationResult.value.matrix;
  if (rhythmResult.status === 'fulfilled') state.rhythm = rhythmResult.value.rhythm;
  if (curationResult.status === 'fulfilled') state.curation = curationResult.value.curation;
  render();
}

async function boot() {
  try {
    const result = await api('/api/v1/session');
    if (result.session.family_id) await loadAll(); else render();
  } catch (_) { logout(); }
}

function go(view) {
  state.view = view; state.error = '';
  if (view === 'history') loadReviews();
  else if (view === 'stats') api('/api/v1/stats').then((result) => { state.stats = result.stats; render(); });
  else if (view === 'book') api('/api/v1/annual-book').then((result) => { state.book = result.book; render(); }).catch(() => render());
  else if (view === 'studio') Promise.allSettled([loadEvents(), api('/api/v1/insights').then((result) => { state.insights = result.insights || []; }), api('/api/v1/plan').then((result) => { state.plan = result.plan; })]).then(() => render());
  else if (view === 'analysis') { if (!state.readiness || !state.participation) loadAnalysis(); else render(); }
  else render();
}

function logout() { state.token = ''; localStorage.removeItem('family_token'); state.family = null; render(); }
function focusAnswer(memberID) { const select = document.querySelector('#answer-member'); if (select) select.value = memberID; document.querySelector('#answer-text')?.focus(); }
async function withdraw(id) { try { await api(`/api/v1/responses/${id}`, { method: 'DELETE' }); await loadToday(); toast('回答已撤回'); } catch (error) { showError(error.message); } }
function setBusy(value) { state.loading = value; document.body.classList.toggle('busy', value); }
function showError(text) { state.error = text; render(); }
function clearError() { state.error = ''; render(); }
function message(id, text) { const node = document.getElementById(id); if (node) node.textContent = text; }

render();
if (state.token) boot();
