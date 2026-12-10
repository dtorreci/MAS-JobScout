package main

const portalHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>MAS-JobScout · Sovereign Private Portal</title>
<style>
  :root{--bg:#0b1120;--card:#111827;--muted:#1f2937;--bd:#273549;--fg:#e5e7eb;--dim:#9ca3af;--acc:#38bdf8;--ok:#22c55e;--warn:#f59e0b;--bad:#ef4444}
  *{box-sizing:border-box}
  body{margin:0;font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;background:var(--bg);color:var(--fg);line-height:1.45}
  .wrap{max-width:1180px;margin:0 auto;padding:20px}
  .card{background:var(--card);border:1px solid var(--bd);border-radius:12px;padding:18px;margin-bottom:16px}
  .row{display:flex;gap:12px;flex-wrap:wrap;align-items:center}
  .grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:12px;margin-bottom:16px}
  .kpi{background:var(--card);border:1px solid var(--bd);border-radius:10px;padding:14px}
  .kpi b{font-size:24px;display:block;color:var(--acc)}
  .kpi span{font-size:12px;color:var(--dim)}
  .badge{display:inline-block;padding:3px 9px;border-radius:999px;font-size:12px;font-weight:600;background:var(--muted);color:var(--fg)}
  .b-ok{background:#052e16;color:#4ade80;border:1px solid #166534}
  .b-acc{background:#082f49;color:#38bdf8;border:1px solid #0369a1}
  .b-bad{background:#450a0a;color:#fca5a5;border:1px solid #991b1b}
  .tabs{display:flex;gap:8px;flex-wrap:wrap;margin-bottom:14px}
  .tab{padding:8px 14px;border-radius:8px;border:1px solid var(--bd);background:var(--card);color:var(--fg);cursor:pointer;font-weight:600}
  .tab.active{background:var(--acc);color:#082f49;border-color:var(--acc)}
  input,textarea,select{width:100%;padding:9px 11px;border-radius:8px;border:1px solid var(--bd);background:#0f172a;color:var(--fg);font-size:14px}
  label{display:block;font-size:12px;color:var(--dim);margin-bottom:4px;font-weight:600}
  .fgrid{display:grid;grid-template-columns:repeat(auto-fit,minmax(230px,1fr));gap:12px}
  button{padding:8px 14px;border-radius:8px;border:1px solid var(--bd);background:var(--acc);color:#082f49;font-weight:700;cursor:pointer}
  button.sec{background:var(--muted);color:var(--fg)}
  button.danger{background:#7f1d1d;color:#fecaca;border-color:#991b1b}
  button.sm{padding:5px 9px;font-size:12px}
  table{width:100%;border-collapse:collapse;font-size:13px}
  th,td{text-align:left;padding:10px 8px;border-bottom:1px solid var(--bd);vertical-align:top}
  th{color:var(--dim);font-size:12px;text-transform:uppercase;letter-spacing:.03em}
  a{color:var(--acc);text-decoration:none}
  a:hover{text-decoration:underline}
  .privacy-bar{background:#052e16;border:1px solid #166534;color:#bbf7d0;padding:10px 14px;border-radius:10px;font-size:13px;margin-bottom:16px}
  .hidden{display:none}
  .msg{padding:10px 12px;border-radius:8px;margin:10px 0;font-size:13px}
  .msg.ok{background:#052e16;color:#86efac}
  .msg.err{background:#450a0a;color:#fca5a5}
  .queue-bar{display:flex;align-items:center;gap:10px;background:#172554;border:1px solid #2563eb;color:#dbeafe;padding:11px 14px;border-radius:10px;font-size:13px;margin-bottom:12px}
  .spin{width:16px;height:16px;border:2.5px solid #60a5fa;border-top-color:transparent;border-radius:50%;display:inline-block;flex-shrink:0;animation:jsSpin .85s linear infinite}
  @keyframes jsSpin{to{transform:rotate(360deg)}}
  .pill-idle{background:#052e16;color:#4ade80;border:1px solid #166534}
  .pill-busy{background:#1e3a8a;color:#93c5fd;border:1px solid #3b82f6}
</style>
</head>
<body>
<div class="wrap">
  <div id="loginView" class="card" style="max-width:540px;margin:60px auto">
    <div class="row" style="justify-content:space-between;margin-bottom:10px">
      <h2 style="margin:0" data-i18n="login_title"></h2>
      <select id="langSelLogin" onchange="setLang(this.value)" style="width:auto;padding:5px 9px;font-size:12px"><option value="es">🌐 ES</option><option value="en">🌐 EN</option><option value="it">🌐 IT</option></select>
    </div>
    <div class="privacy-bar" id="loginPrivacyBox"></div>
    <label for="tok" data-i18n="token_label"></label>
    <input id="tok" type="password" placeholder="js_...">
    <div style="margin-top:12px"><button onclick="doLogin()" data-i18n="login_btn"></button></div>
    <div id="loginMsg"></div>
  </div>

  <div id="appView" class="hidden">
    <div class="row" style="justify-content:space-between;margin-bottom:12px">
      <div>
        <h2 style="margin:0">MAS-JobScout <span id="ownerBadge" class="badge b-acc"></span> <span id="aiStatusPill" class="badge pill-idle"></span></h2>
        <div style="font-size:12px;color:var(--dim)" id="postureLine"></div>
      </div>
      <div class="row">
        <select id="langSelApp" onchange="setLang(this.value)" style="width:auto;padding:5px 9px;font-size:12px"><option value="es">🌐 ES</option><option value="en">🌐 EN</option><option value="it">🌐 IT</option></select>
        <button class="sec" onclick="loadDash()" data-i18n="refresh_btn"></button>
        <button class="sec" onclick="doLogout()" data-i18n="logout_btn"></button>
      </div>
    </div>

    <div class="privacy-bar">
      <b data-i18n="sovereign_mode"></b> <span id="aiBanner"></span>
    </div>

    <div class="grid" id="kpiGrid"></div>

    <div class="tabs">
      <button class="tab active" data-tab="opps" onclick="showTab('opps',this)" data-i18n="tab_opps"></button>
      <button class="tab" data-tab="profile" onclick="showTab('profile',this)" data-i18n="tab_profile"></button>
      <button class="tab" data-tab="tailor" onclick="showTab('tailor',this)" data-i18n="tab_tailor"></button>
      <button class="tab" data-tab="prep" onclick="showTab('prep',this)" data-i18n="tab_prep"></button>
      <button class="tab" data-tab="tracker" onclick="showTab('tracker',this)" data-i18n="tab_tracker"></button>
      <button class="tab" data-tab="funding" onclick="showTab('funding',this)" data-i18n="tab_funding"></button>
    </div>

    <div id="ollamaQueueBox"></div>
    <div id="statusBox"></div>

    <div id="tab-opps" class="card">
      <div class="row" style="justify-content:space-between;margin-bottom:10px">
        <div>
          <h3 style="margin:0" data-i18n="opps_heading"></h3>
          <div id="funnelLine" style="font-size:12px;color:var(--dim);margin-top:4px"></div>
          <label style="display:inline-flex;align-items:center;gap:6px;margin-top:6px;cursor:pointer"><input type="checkbox" id="showDisqChk" onchange="renderOpps()" style="width:auto"> <span id="showDisqLbl"></span></label>
        </div>
        <div class="row">
          <input id="sweepQ" style="width:220px">
          <input id="sweepLoc" style="width:140px">
          <button onclick="runSweep()" data-i18n="search_btn"></button>
        </div>
      </div>
      <div style="overflow-x:auto"><table id="oppsTbl"></table></div>
    </div>

    <div id="tab-profile" class="card hidden">
      <h3 style="margin-top:0" data-i18n="profile_heading"></h3>
      <p style="font-size:13px;color:var(--dim)" id="profileIntro"></p>
      <div class="fgrid">
        <div><label data-i18n="lbl_country"></label><input id="p_country" value="Spain"></div>
        <div><label data-i18n="lbl_city"></label><input id="p_city"></div>
        <div><label data-i18n="lbl_cat"></label><input id="p_cat"></div>
        <div><label data-i18n="lbl_langs"></label><input id="p_langs" value="English,Spanish"></div>
        <div><label data-i18n="lbl_t1"></label><input id="p_t1"></div>
        <div><label data-i18n="lbl_t2"></label><input id="p_t2"></div>
        <div><label data-i18n="lbl_core"></label><input id="p_core"></div>
        <div><label data-i18n="lbl_bonus"></label><input id="p_bonus"></div>
        <div><label data-i18n="lbl_reg"></label><input id="p_reg" value="Spain,Europe,EU,EMEA,Worldwide,Anywhere,Global"></div>
        <div><label data-i18n="lbl_rej"></label><input id="p_rej" value="intern,internship,sales manager,sales assistant,counsel,lawyer"></div>
        <div><label data-i18n="lbl_sal"></label><input id="p_sal" type="number" value="0"></div>
        <div><label data-i18n="lbl_cur"></label><select id="p_cur"><option>EUR</option><option>USD</option><option>GBP</option></select></div>
      </div>
      <div class="row" style="margin:12px 0">
        <label style="display:flex;align-items:center;gap:6px"><input type="checkbox" id="p_rem" checked style="width:auto"> <span data-i18n="chk_remote"></span></label>
        <label style="display:flex;align-items:center;gap:6px"><input type="checkbox" id="p_hyb" style="width:auto"> <span data-i18n="chk_hybrid"></span></label>
        <label style="display:flex;align-items:center;gap:6px"><input type="checkbox" id="p_ons" style="width:auto"> <span data-i18n="chk_onsite"></span></label>
        <label style="display:flex;align-items:center;gap:6px"><input type="checkbox" id="p_frl" style="width:auto"> <span data-i18n="chk_freelance"></span></label>
      </div>
      <div><label data-i18n="lbl_sum"></label><textarea id="p_sum" rows="3"></textarea></div>
      <div class="row" style="margin-top:14px;justify-content:space-between">
        <button onclick="saveProfile()" data-i18n="save_profile_btn"></button>
        <button class="danger" onclick="wipeProfile()" data-i18n="wipe_profile_btn"></button>
      </div>
    </div>

    <div id="tab-tailor" class="card hidden">
      <h3 style="margin-top:0" data-i18n="tailor_heading"></h3>
      <div id="tailorBox"></div>
    </div>

    <div id="tab-prep" class="card hidden">
      <h3 style="margin-top:0" data-i18n="prep_heading"></h3>
      <div id="prepBox"></div>
    </div>

    <div id="tab-tracker" class="card hidden">
      <h3 style="margin-top:0" data-i18n="tracker_heading"></h3>
      <div style="overflow-x:auto"><table id="appsTbl"></table></div>
      <h3 data-i18n="followups_heading"></h3>
      <div style="overflow-x:auto"><table id="fupTbl"></table></div>
    </div>

    <div id="tab-funding" class="card hidden">
      <div class="row" style="justify-content:space-between;margin-bottom:10px">
        <h3 style="margin:0" data-i18n="funding_heading"></h3>
        <button onclick="runFundingSweep()" data-i18n="funding_btn"></button>
      </div>
      <div style="overflow-x:auto"><table id="fundTbl"></table></div>
    </div>
  </div>
</div>

<script>
const I18N = {
  es: {
    page_title: 'MAS-JobScout · Portal Privado Soberano',
    login_title: 'MAS-JobScout · Portal Privado',
    login_privacy: '<b>Privacidad garantizada por diseño:</b><br>• IA <b>100% Ollama local</b> en el servidor (cero envío a OpenAI/Google).<br>• <b>Nunca subas tu CV en PDF</b>: usa el formulario anónimo Zero-CV o el CLI local <code>jobscout-push --privacy-strict</code>.<br>• Aislamiento estricto por token SHA-256: solo ves tus propios datos.',
    token_label: 'Token personal (js_...)',
    token_ph: 'js_tuusuario_...',
    login_btn: 'Entrar a mi espacio privado',
    invalid_token: 'Token inválido.',
    refresh_btn: 'Actualizar',
    logout_btn: 'Salir',
    sovereign_mode: 'Modo Soberano Activo:',
    ai_banner_suffix: '· Cero LLMs Cloud · Cero CVs crudos persistidos',
    tab_opps: 'Ofertas',
    tab_profile: 'Mi Perfil (Zero-CV)',
    tab_tailor: 'CV Tailoring',
    tab_prep: 'Interview Prep',
    tab_tracker: 'Tracker & Follow-Ups',
    tab_funding: 'Funding Radar',
    kpi_opps: 'Ofertas Verificadas',
    kpi_top: 'Top Match (>=80)',
    kpi_funded: 'Recién Financiadas',
    kpi_tailor: 'CV Tailoring',
    kpi_prep: 'Interview Prep',
    kpi_apps: 'Candidaturas',
    opps_heading: 'Ofertas Verificadas y Puntuadas',
    search_q_ph: 'Query (ej. AI cloud architect)',
    search_loc_ph: 'País o "remote"',
    search_btn: 'Buscar nuevas ofertas',
    show_disq: (n)=>'Mostrar descalificadas ('+n+')',
    funnel_fmt: (f)=>'Embudo en vivo: '+f.raw_ingested+' recibidas → '+f.gate_qualified+' pasaron filtro CEL → '+f.ai_verdicts+' evaluadas por Ollama → '+f.scored_total+' puntuadas',
    empty_opps_default: 'Sin ofertas puntuadas todavía. Guarda tu perfil anónimo y pulsa "Buscar nuevas ofertas".',
    empty_opps_filtered: (n)=>'Se analizaron '+n+' vacantes, pero el filtro Zero-AI las descartó todas. Revisa en "Mi Perfil" que "Roles Prioritarios" sean títulos cortos separados por coma (ej. Innovation, AI Architect, Cloud Architect) y busca con tu país en inglés (ej. Spain) o "remote".',
    empty_opps_scoring: (n)=>n+' vacantes pasaron el filtro Zero-AI y están siendo evaluadas por Ollama local... pulsa Actualizar en unos segundos.',
    th_score: 'Score', th_role: 'Empresa & Puesto', th_salary: 'Salario / Comps', th_gaps: 'Gaps ATS', th_actions: 'Acciones',
    none: 'Ninguno',
    profile_heading: 'Perfil Técnico Anónimo (Zero-CV · Sin PII)',
    profile_intro: 'Rellena solo tus datos profesionales. <b>No escribas</b> tu nombre real, teléfono, email, DNI ni dirección. Si prefieres extraer skills desde tu PDF en local sin subir el archivo, usa <code>jobscout-push --cv tu_cv.pdf --privacy-strict --dry-run --print-json</code>.',
    lbl_country: 'País o Regiones (CSV en inglés, ej. Spain, Europe, France)',
    lbl_city: 'Ciudad (solo si buscas híbrido/presencial)',
    lbl_cat: 'Categoría Principal',
    lbl_langs: 'Idiomas (CSV en inglés)',
    lbl_t1: 'Roles Prioritarios — títulos cortos separados por coma (NO un párrafo)',
    lbl_t2: 'Roles Secundarios (CSV)',
    lbl_core: 'Core Skills (CSV)',
    lbl_bonus: 'Bonus Skills (CSV)',
    lbl_reg: 'Regiones Remotas (CSV en inglés)',
    lbl_rej: 'Palabras a Rechazar en Título (CSV)',
    lbl_sal: 'Salario Mínimo Anual',
    lbl_cur: 'Divisa',
    lbl_sum: 'Resumen técnico anónimo (2-3 frases sin datos personales)',
    ph_city: 'Madrid (opcional)',
    ph_cat: 'Backend, AI, Innovation, Product...',
    ph_t1: 'Innovation,Head of Innovation,AI Architect,Cloud Architect',
    ph_t2: 'Platform Engineer,Solutions Architect',
    ph_core: 'go,python,postgresql,docker,kubernetes',
    ph_bonus: 'kafka,mqtt,llm,terraform',
    ph_sum: 'Perfil senior con 8+ años en arquitectura cloud, sistemas distribuidos e IA.',
    chk_remote: 'Remoto 100%', chk_hybrid: 'Híbrido', chk_onsite: 'Presencial', chk_freelance: 'Freelance / B2B',
    save_profile_btn: 'Guardar Perfil Anónimo',
    wipe_profile_btn: 'Borrar / Anonimizar mi Perfil',
    warn_t1_para: 'Aviso: "Roles Prioritarios" debe contener títulos cortos separados por coma (ej. Innovation, AI Architect, Cloud Architect), no un párrafo de CV.',
    msg_profile_saved: (n)=>'Perfil anónimo guardado (PII redactada en servidor: '+n+', cero CVs crudos persistidos).',
    confirm_wipe: '¿Sobrescribir tu perfil con un registro vacío y anonimizado?',
    msg_wiped: 'Perfil borrado y anonimizado.',
    msg_wipe_err: 'Error al borrar perfil.',
    msg_sweep_ok: (q,loc)=>'Búsqueda lanzada (query="'+(q||'default')+'", ubicación="'+loc+'", max=15/fuente). Actualizando resultados de Ollama...',
    msg_sweep_err: 'Error lanzando búsqueda.',
    msg_triage_sending: (a,c)=>'Registrando "'+a+'" para '+c+'...',
    msg_triage_ok: (a,c,extra)=>'Acción "'+a+'" registrada para '+c+extra,
    extra_tailor: ' — generando plan de CV Tailoring con Ollama local...',
    extra_prep: ' — generando pack de Interview Prep con Ollama local...',
    tailor_heading: 'CV Tailoring (disparado al marcar Shortlist)',
    empty_tailor: 'Marca una oferta como Shortlist para generar sugerencias de CV automáticamente con Ollama local.',
    lbl_ats_kw: 'ATS Keywords', lbl_headline: 'Titular', lbl_bullets: 'Ajustes de Bullets', lbl_gaps: 'Plan de Gaps', lbl_hook: 'Gancho de Presentación',
    prep_heading: 'Interview Prep & Negociación Salarial (disparado al marcar Interview)',
    empty_prep: 'Marca una oferta como Interview para generar un pack de preparación + estrategia salarial.',
    lbl_tech_q: 'Preguntas Técnicas', lbl_beh_q: 'Preguntas Conductuales', lbl_gap_def: 'Defensa de Gaps', lbl_sal_strat: 'Negociación Salarial', lbl_comp_res: 'Empresa & Funding',
    tracker_heading: 'Mi Tracker de Candidaturas (60 días)',
    followups_heading: 'Recordatorios de Follow-Up',
    empty_apps: 'Sin candidaturas registradas aún.',
    empty_fups: 'Sin recordatorios pendientes.',
    th_comp: 'Empresa', th_title: 'Rol', th_status: 'Estado', th_updated: 'Actualizado', th_notes: 'Notas', th_rec: 'Recomendación',
    funding_heading: 'Funding Radar (RSS Abierto · Alternativa soberana a Crunchbase)',
    queue_jobs: (n)=>'Ollama local está evaluando '+n+' vacante(s) en cola (CPU local ~20-35s/oferta)... actualizando cada 8s.',
    queue_copilot: 'Ollama local está generando tu CV Tailoring / Interview Prep (CPU local ~20-35s)... actualizando cada 8s.',
    queue_both: (n)=>'Ollama local está evaluando '+n+' vacante(s) y generando tu asistente de CV/Entrevista... actualizando cada 8s.',
    queue_sweep: 'Buscando nuevas ofertas en las fuentes verificadas y enviando al filtro CEL / Ollama...',
    ai_idle: '● IA local lista',
    ai_busy: (s)=>'↻ IA local trabajando ('+s+'s)',
    funding_btn: 'Actualizar Funding Radar',
    msg_funding_ok: 'Rastreo de rondas de financiación lanzado (TechCrunch, EU-Startups, Crunchbase News, Sifted)... actualizando...',
    msg_funding_err: 'Error lanzando el rastreo de financiación.',
    empty_funding: 'Sin señales de financiación registradas aún. Pulsa "Actualizar Funding Radar".',
    th_round: 'Ronda', th_amount: 'Importe', th_ats: 'ATS Slug', th_source: 'Fuente', th_news: 'Noticia'
  },
  en: {
    page_title: 'MAS-JobScout · Sovereign Private Portal',
    login_title: 'MAS-JobScout · Private Portal',
    login_privacy: '<b>Privacy by design:</b><br>• <b>100% Local Ollama AI</b> on this server (zero OpenAI/Google forwarding).<br>• <b>Never upload your PDF resume</b>: use the Zero-CV anonymous form or the local CLI <code>jobscout-push --privacy-strict</code>.<br>• Strict SHA-256 token isolation: you only see your own private space.',
    token_label: 'Personal token (js_...)',
    token_ph: 'js_yourname_...',
    login_btn: 'Sign in to my private space',
    invalid_token: 'Invalid token.',
    refresh_btn: 'Refresh',
    logout_btn: 'Sign out',
    sovereign_mode: 'Sovereign Mode Active:',
    ai_banner_suffix: '· Zero Cloud LLMs · Zero Raw CVs Stored',
    tab_opps: 'Opportunities',
    tab_profile: 'My Profile (Zero-CV)',
    tab_tailor: 'CV Tailoring',
    tab_prep: 'Interview Prep',
    tab_tracker: 'Tracker & Follow-Ups',
    tab_funding: 'Funding Radar',
    kpi_opps: 'Verified Matches',
    kpi_top: 'Top Match (>=80)',
    kpi_funded: 'Recently Funded',
    kpi_tailor: 'CV Tailoring',
    kpi_prep: 'Interview Prep',
    kpi_apps: 'Applications',
    opps_heading: 'Verified & Scored Job Opportunities',
    search_q_ph: 'Query (e.g. AI cloud architect)',
    search_loc_ph: 'Country or "remote"',
    search_btn: 'Search new jobs',
    show_disq: (n)=>'Show disqualified ('+n+')',
    funnel_fmt: (f)=>'Live funnel: '+f.raw_ingested+' ingested → '+f.gate_qualified+' passed CEL gate → '+f.ai_verdicts+' reviewed by Ollama → '+f.scored_total+' scored',
    empty_opps_default: 'No scored opportunities yet. Save your anonymous profile and click "Search new jobs".',
    empty_opps_filtered: (n)=>n+' postings were scanned, but the Zero-AI filter dropped them all. Make sure "Priority Roles" in My Profile are short comma-separated job titles (e.g. Product Manager, AI Architect) and try searching with your country or "remote".',
    empty_opps_scoring: (n)=>n+' postings passed the Zero-AI gate and are being scored by local Ollama... click Refresh in a few seconds.',
    th_score: 'Score', th_role: 'Company & Role', th_salary: 'Salary / Comps', th_gaps: 'ATS Gaps', th_actions: 'Actions',
    none: 'None',
    profile_heading: 'Anonymous Technical Profile (Zero-CV · Zero PII)',
    profile_intro: 'Enter only professional criteria. <b>Do NOT enter</b> your real name, phone, email, national ID, or street address. To extract skills locally from a PDF without uploading it, use <code>jobscout-push --cv resume.pdf --privacy-strict --dry-run --print-json</code>.',
    lbl_country: 'Country or Regions (CSV, e.g. Spain, Europe, UK, US)',
    lbl_city: 'City (only if open to hybrid/on-site)',
    lbl_cat: 'Primary Category',
    lbl_langs: 'Spoken Languages (CSV)',
    lbl_t1: 'Priority Roles — short comma-separated titles (NOT a paragraph)',
    lbl_t2: 'Secondary Roles (CSV)',
    lbl_core: 'Core Skills (CSV)',
    lbl_bonus: 'Bonus Skills (CSV)',
    lbl_reg: 'Allowed Remote Regions (CSV)',
    lbl_rej: 'Reject Title Keywords (CSV)',
    lbl_sal: 'Minimum Annual Salary',
    lbl_cur: 'Currency',
    lbl_sum: 'Anonymous technical summary (2-3 sentences, no personal info)',
    ph_city: 'London, Madrid, New York (optional)',
    ph_cat: 'Backend, AI, Innovation, Product...',
    ph_t1: 'Backend Engineer,Staff Engineer,AI Architect,Product Manager',
    ph_t2: 'Platform Engineer,Solutions Architect',
    ph_core: 'go,python,postgresql,docker,kubernetes',
    ph_bonus: 'kafka,mqtt,llm,terraform',
    ph_sum: 'Senior engineer with 8+ years building cloud platforms, distributed systems, and AI workflows.',
    chk_remote: '100% Remote', chk_hybrid: 'Hybrid', chk_onsite: 'On-site', chk_freelance: 'Freelance / B2B',
    save_profile_btn: 'Save Anonymous Profile',
    wipe_profile_btn: 'Wipe / Anonymize My Profile',
    warn_t1_para: 'Notice: "Priority Roles" should be short comma-separated titles (e.g. AI Architect, Cloud Architect), not a full paragraph.',
    msg_profile_saved: (n)=>'Anonymous profile saved (server PII redacted: '+n+', zero raw CVs stored).',
    confirm_wipe: 'Overwrite your profile with an empty anonymized record?',
    msg_wiped: 'Profile wiped and anonymized.',
    msg_wipe_err: 'Failed to wipe profile.',
    msg_sweep_ok: (q,loc)=>'Sweep started (query="'+(q||'default')+'", location="'+loc+'", max=15/source). Refreshing local Ollama results...',
    msg_sweep_err: 'Failed to start job sweep.',
    msg_triage_sending: (a,c)=>'Recording "'+a+'" for '+c+'...',
    msg_triage_ok: (a,c,extra)=>'Action "'+a+'" recorded for '+c+extra,
    extra_tailor: ' — generating CV Tailoring plan with local Ollama...',
    extra_prep: ' — generating Interview Prep & salary brief with local Ollama...',
    tailor_heading: 'CV Tailoring (triggered on Shortlist)',
    empty_tailor: 'Click Shortlist on any opportunity to automatically generate tailored CV suggestions with local Ollama.',
    lbl_ats_kw: 'ATS Keywords', lbl_headline: 'Headline', lbl_bullets: 'Bullet Rewrites', lbl_gaps: 'Gap Mitigation', lbl_hook: 'Cover Note Hook',
    prep_heading: 'Interview Prep & Salary Strategy (triggered on Interview)',
    empty_prep: 'Click Interview on any opportunity to generate an interview & salary negotiation brief.',
    lbl_tech_q: 'Technical Questions', lbl_beh_q: 'Behavioral Questions', lbl_gap_def: 'Gap Defense', lbl_sal_strat: 'Salary Negotiation Strategy', lbl_comp_res: 'Company & Funding Notes',
    tracker_heading: 'My Application Tracker (60 days)',
    followups_heading: 'Pending Follow-Up Reminders',
    empty_apps: 'No applications recorded yet.',
    empty_fups: 'No pending follow-ups.',
    th_comp: 'Company', th_title: 'Role', th_status: 'Status', th_updated: 'Updated', th_notes: 'Notes', th_rec: 'Recommendation',
    funding_heading: 'Funding Radar (Open RSS · Sovereign Crunchbase Alternative)',
    queue_jobs: (n)=>'Local Ollama is scoring '+n+' queued job(s) (CPU ~20-35s/job)... auto-refreshing every 8s.',
    queue_copilot: 'Local Ollama is generating your CV Tailoring / Interview Prep brief (CPU ~20-35s)... auto-refreshing every 8s.',
    queue_both: (n)=>'Local Ollama is scoring '+n+' job(s) and generating your CV/Interview brief... auto-refreshing every 8s.',
    queue_sweep: 'Fetching new job postings from verified sources and queueing for CEL / Ollama...',
    ai_idle: '● Local AI ready',
    ai_busy: (s)=>'↻ Local AI working ('+s+'s)',
    funding_btn: 'Refresh Funding Radar',
    msg_funding_ok: 'Funding sweep triggered (TechCrunch, EU-Startups, Crunchbase News, Sifted)... refreshing...',
    msg_funding_err: 'Failed to trigger funding sweep.',
    empty_funding: 'No funding signals ingested yet. Click "Refresh Funding Radar".',
    th_round: 'Round', th_amount: 'Amount', th_ats: 'ATS Slug', th_source: 'Source', th_news: 'Headline'
  },
  it: {
    page_title: 'MAS-JobScout · Portale Privato Sovrano',
    login_title: 'MAS-JobScout · Portale Privato',
    login_privacy: '<b>Privacy by design:</b><br>• IA <b>100% Ollama locale</b> su questo server (zero invio a OpenAI/Google).<br>• <b>Non caricare mai il tuo CV in PDF</b>: usa il modulo anonimo Zero-CV oppure la CLI locale <code>jobscout-push --privacy-strict</code>.<br>• Isolamento rigoroso tramite token SHA-256: vedi solo il tuo spazio privato.',
    token_label: 'Token personale (js_...)',
    token_ph: 'js_tuonome_...',
    login_btn: 'Accedi al mio spazio privato',
    invalid_token: 'Token non valido.',
    refresh_btn: 'Aggiorna',
    logout_btn: 'Esci',
    sovereign_mode: 'Modalità Sovrana Attiva:',
    ai_banner_suffix: '· Zero LLM Cloud · Zero CV originali salvati',
    tab_opps: 'Offerte',
    tab_profile: 'Il Mio Profilo (Zero-CV)',
    tab_tailor: 'CV Tailoring',
    tab_prep: 'Interview Prep',
    tab_tracker: 'Tracker & Follow-Up',
    tab_funding: 'Funding Radar',
    kpi_opps: 'Offerte Verificate',
    kpi_top: 'Top Match (>=80)',
    kpi_funded: 'Appena Finanziate',
    kpi_tailor: 'CV Tailoring',
    kpi_prep: 'Interview Prep',
    kpi_apps: 'Candidature',
    opps_heading: 'Offerte Verificate e Valutate',
    search_q_ph: 'Query (es. AI cloud architect)',
    search_loc_ph: 'Paese o "remote"',
    search_btn: 'Cerca nuove offerte',
    show_disq: (n)=>'Mostra scartate ('+n+')',
    funnel_fmt: (f)=>'Funnel live: '+f.raw_ingested+' ricevute → '+f.gate_qualified+' passate al filtro CEL → '+f.ai_verdicts+' valutate da Ollama → '+f.scored_total+' classificate',
    empty_opps_default: 'Nessuna offerta valutata ancora. Salva il tuo profilo anonimo e clicca su "Cerca nuove offerte".',
    empty_opps_filtered: (n)=>n+' annunci analizzati, ma il filtro Zero-AI li ha scartati tutti. Verifica in "Il Mio Profilo" che "Ruoli Prioritari" siano titoli brevi separati da virgola (es. AI Architect, Backend Engineer) e prova con il paese in inglese (es. Italy) o "remote".',
    empty_opps_scoring: (n)=>n+' annunci hanno superato il filtro Zero-AI e sono in valutazione da Ollama locale... clicca su Aggiorna tra qualche secondo.',
    th_score: 'Score', th_role: 'Azienda & Ruolo', th_salary: 'RAL / Comps', th_gaps: 'Gap ATS', th_actions: 'Azioni',
    none: 'Nessuno',
    profile_heading: 'Profilo Tecnico Anonimo (Zero-CV · Zero PII)',
    profile_intro: 'Inserisci solo criteri professionali. <b>Non scrivere</b> il tuo nome reale, telefono, email, codice fiscale o indirizzo. Per estrarre le skill in locale dal PDF senza caricarlo, usa <code>jobscout-push --cv cv.pdf --privacy-strict --dry-run --print-json</code>.',
    lbl_country: 'Paese o Regioni (CSV in inglese, es. Italy, Europe, Spain)',
    lbl_city: 'Città (solo se cerchi ibrido/in sede)',
    lbl_cat: 'Categoria Principale',
    lbl_langs: 'Lingue parlate (CSV in inglese)',
    lbl_t1: 'Ruoli Prioritari — titoli brevi separati da virgola (NON un paragrafo)',
    lbl_t2: 'Ruoli Secondari (CSV)',
    lbl_core: 'Core Skills (CSV)',
    lbl_bonus: 'Bonus Skills (CSV)',
    lbl_reg: 'Regioni Remote (CSV in inglese)',
    lbl_rej: 'Parole da Escludere nel Titolo (CSV)',
    lbl_sal: 'RAL Minima Annuale',
    lbl_cur: 'Valuta',
    lbl_sum: 'Sintesi tecnica anonima (2-3 frasi, senza dati personali)',
    ph_city: 'Milano, Roma (opzionale)',
    ph_cat: 'Backend, AI, Innovation, Product...',
    ph_t1: 'Backend Engineer,Staff Engineer,AI Architect,Product Manager',
    ph_t2: 'Platform Engineer,Solutions Architect',
    ph_core: 'go,python,postgresql,docker,kubernetes',
    ph_bonus: 'kafka,mqtt,llm,terraform',
    ph_sum: 'Profilo senior con 8+ anni in architetture cloud, sistemi distribuiti e IA.',
    chk_remote: '100% Remoto', chk_hybrid: 'Ibrido', chk_onsite: 'In sede', chk_freelance: 'Freelance / P.IVA',
    save_profile_btn: 'Salva Profilo Anonimo',
    wipe_profile_btn: 'Cancella / Anonimizza Profilo',
    warn_t1_para: 'Attenzione: "Ruoli Prioritari" deve contenere titoli brevi separati da virgola (es. AI Architect, Cloud Architect), non un paragrafo intero.',
    msg_profile_saved: (n)=>'Profilo anonimo salvato (PII oscurate lato server: '+n+', zero CV originali salvati).',
    confirm_wipe: 'Sovrascrivere il tuo profilo con un record vuoto e anonimizzato?',
    msg_wiped: 'Profilo cancellato e anonimizzato.',
    msg_wipe_err: 'Errore durante la cancellazione del profilo.',
    msg_sweep_ok: (q,loc)=>'Ricerca avviata (query="'+(q||'default')+'", località="'+loc+'", max=15/fonte). Aggiornamento risultati da Ollama locale...',
    msg_sweep_err: 'Errore durante l\'avvio della ricerca.',
    msg_triage_sending: (a,c)=>'Registrazione "'+a+'" per '+c+'...',
    msg_triage_ok: (a,c,extra)=>'Azione "'+a+'" registrata per '+c+extra,
    extra_tailor: ' — generazione piano CV Tailoring con Ollama locale...',
    extra_prep: ' — generazione pack Interview Prep & negoziazione con Ollama locale...',
    tailor_heading: 'CV Tailoring (attivato con Shortlist)',
    empty_tailor: 'Clicca su Shortlist su un\'offerta per generare automaticamente suggerimenti per il CV con Ollama locale.',
    lbl_ats_kw: 'Keyword ATS', lbl_headline: 'Titolo', lbl_bullets: 'Adattamento Bullet', lbl_gaps: 'Gestione Gap', lbl_hook: 'Spunto Presentazione',
    prep_heading: 'Interview Prep & Negoziazione RAL (attivato con Interview)',
    empty_prep: 'Clicca su Interview su un\'offerta per generare domande e strategia salariale.',
    lbl_tech_q: 'Domande Tecniche', lbl_beh_q: 'Domande Comportamentali', lbl_gap_def: 'Difesa dei Gap', lbl_sal_strat: 'Negoziazione Salariale', lbl_comp_res: 'Azienda & Funding',
    tracker_heading: 'Il Mio Tracker Candidature (60 giorni)',
    followups_heading: 'Promemoria Follow-Up in sospeso',
    empty_apps: 'Nessuna candidatura registrata ancora.',
    empty_fups: 'Nessun follow-up in sospeso.',
    th_comp: 'Azienda', th_title: 'Ruolo', th_status: 'Stato', th_updated: 'Aggiornato', th_notes: 'Note', th_rec: 'Consiglio',
    funding_heading: 'Funding Radar (RSS Aperti · Alternativa sovrana a Crunchbase)',
    queue_jobs: (n)=>'Ollama locale sta valutando '+n+' offerta/e in coda (CPU ~20-35s/offerta)... aggiornamento ogni 8s.',
    queue_copilot: 'Ollama locale sta generando il tuo CV Tailoring / Interview Prep (CPU ~20-35s)... aggiornamento ogni 8s.',
    queue_both: (n)=>'Ollama locale sta valutando '+n+' offerta/e e generando il tuo assistente CV/Colloquio... aggiornamento ogni 8s.',
    queue_sweep: 'Ricerca nuove offerte dalle fonti verificate e invio a filtro CEL / Ollama...',
    ai_idle: '● IA locale pronta',
    ai_busy: (s)=>'↻ IA locale al lavoro ('+s+'s)',
    funding_btn: 'Aggiorna Funding Radar',
    msg_funding_ok: 'Scansione round di finanziamento avviata (TechCrunch, EU-Startups, Crunchbase News, Sifted)... aggiornamento...',
    msg_funding_err: 'Errore durante l\'aggiornamento del Funding Radar.',
    empty_funding: 'Nessun segnale di finanziamento registrato ancora. Clicca su "Aggiorna Funding Radar".',
    th_round: 'Round', th_amount: 'Importo', th_ats: 'ATS Slug', th_source: 'Fonte', th_news: 'Notizia'
  }
};

function detectLang(){
  const saved = localStorage.getItem('js_lang');
  if(saved === 'es' || saved === 'en' || saved === 'it') return saved;
  const nav = String((navigator.languages && navigator.languages[0]) || navigator.language || 'en').toLowerCase();
  if(nav.startsWith('es')) return 'es';
  if(nav.startsWith('it')) return 'it';
  return 'en';
}
let LANG = detectLang();
function t(key){ return (I18N[LANG] && I18N[LANG][key]) || I18N.en[key] || key; }
function setLang(l){
  if(!I18N[l]) return;
  LANG = l;
  localStorage.setItem('js_lang', LANG);
  applyLang();
  if(DATA) renderAll();
}
function applyLang(){
  document.documentElement.lang = LANG;
  document.title = t('page_title');
  document.getElementById('langSelLogin').value = LANG;
  document.getElementById('langSelApp').value = LANG;
  document.querySelectorAll('[data-i18n]').forEach(el => {
    const v = t(el.getAttribute('data-i18n'));
    if(typeof v === 'string') el.textContent = v;
  });
  document.getElementById('loginPrivacyBox').innerHTML = t('login_privacy');
  document.getElementById('profileIntro').innerHTML = t('profile_intro');
  document.getElementById('tok').placeholder = t('token_ph');
  document.getElementById('sweepQ').placeholder = t('search_q_ph');
  document.getElementById('sweepLoc').placeholder = t('search_loc_ph');
  document.getElementById('p_city').placeholder = t('ph_city');
  document.getElementById('p_cat').placeholder = t('ph_cat');
  document.getElementById('p_t1').placeholder = t('ph_t1');
  document.getElementById('p_t2').placeholder = t('ph_t2');
  document.getElementById('p_core').placeholder = t('ph_core');
  document.getElementById('p_bonus').placeholder = t('ph_bonus');
  document.getElementById('p_sum').placeholder = t('ph_sum');
}

let DATA = null;
let autoPollTimer = null;
let tickTimer = null;
let busyStartedAt = 0;
let sweepBusyUntil = 0;
let pendingCopilot = null; // {kind:'tailor'|'prep', prevTs:string, until:number}
let profileHydrated = false;
function stopAutoPoll(){
  if(autoPollTimer){ clearInterval(autoPollTimer); autoPollTimer = null; }
  if(tickTimer){ clearInterval(tickTimer); tickTimer = null; }
  busyStartedAt = 0;
}
function updateQueueStatus(){
  const box = document.getElementById('ollamaQueueBox');
  const pill = document.getElementById('aiStatusPill');
  if(!DATA){ box.innerHTML = ''; if(pill){ pill.textContent = ''; } stopAutoPoll(); return; }
  const f = DATA.funnel || {pending_jobs:0,pending_tailor:0,pending_prep:0};
  const pendingJobs = Math.max(0, f.pending_jobs || 0);
  const serverCopilot = ((f.pending_tailor || 0) + (f.pending_prep || 0)) > 0;
  if(pendingCopilot){
    const latestTs = pendingCopilot.kind === 'tailor'
      ? ((DATA.cv_tailoring && DATA.cv_tailoring[0] && DATA.cv_tailoring[0].generated_at) || '')
      : ((DATA.interview_prep && DATA.interview_prep[0] && DATA.interview_prep[0].prepared_at) || '');
    if(Date.now() > pendingCopilot.until || (latestTs && latestTs !== pendingCopilot.prevTs)){
      pendingCopilot = null;
    }
  }
  const hasCopilot = serverCopilot || !!pendingCopilot;
  const hasSweep = Date.now() < sweepBusyUntil;
  if(pendingJobs > 0 || hasCopilot || hasSweep){
    if(!busyStartedAt) busyStartedAt = Date.now();
    const secs = Math.max(1, Math.floor((Date.now() - busyStartedAt) / 1000));
    let msg = '';
    if(pendingJobs > 0 && hasCopilot) msg = t('queue_both')(pendingJobs);
    else if(pendingJobs > 0) msg = t('queue_jobs')(pendingJobs);
    else if(hasCopilot) msg = t('queue_copilot');
    else msg = t('queue_sweep');
    box.innerHTML = '<div class="queue-bar"><span class="spin"></span><div><b>'+esc(t('ai_busy')(secs))+'</b> — '+esc(msg)+'</div></div>';
    if(pill){ pill.className = 'badge pill-busy'; pill.textContent = t('ai_busy')(secs); }
    if(!autoPollTimer){ autoPollTimer = setInterval(()=>{ loadDash(true); }, 8000); }
    if(!tickTimer){ tickTimer = setInterval(()=>{ updateQueueStatus(); }, 1000); }
  } else {
    box.innerHTML = '';
    if(pill){ pill.className = 'badge pill-idle'; pill.textContent = t('ai_idle'); }
    stopAutoPoll();
  }
}
function esc(s){return String(s??'').replace(/[&<>"']/g,m=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[m]))}
function setMsg(txt, ok=true){document.getElementById('statusBox').innerHTML = txt ? '<div class="msg '+(ok?'ok':'err')+'">'+esc(txt)+'</div>' : '';}
function showTab(name, btn){
  document.querySelectorAll('[id^="tab-"]').forEach(el=>el.classList.add('hidden'));
  document.getElementById('tab-'+name).classList.remove('hidden');
  document.querySelectorAll('.tab').forEach(b=>b.classList.remove('active'));
  if(btn) btn.classList.add('active');
}
async function doLogin(){
  const tok = document.getElementById('tok').value.trim();
  const r = await fetch('/api/v1/auth/login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({token:tok})});
  if(!r.ok){document.getElementById('loginMsg').innerHTML='<div class="msg err">'+esc(t('invalid_token'))+'</div>';return;}
  document.getElementById('tok').value='';
  await loadDash();
}
async function doLogout(){
  stopAutoPoll();
  pendingCopilot = null;
  profileHydrated = false;
  await fetch('/api/v1/auth/logout',{method:'POST'});
  document.getElementById('appView').classList.add('hidden');
  document.getElementById('loginView').classList.remove('hidden');
}
function renderAll(isAutoPoll=false){
  document.getElementById('ownerBadge').textContent = DATA.owner.display_name + ' (' + DATA.owner.owner_id + ')';
  document.getElementById('postureLine').textContent = 'Namespace: ' + DATA.owner.bindu_group + ' · ' + DATA.privacy_posture.owner_isolation;
  document.getElementById('aiBanner').textContent = DATA.privacy_posture.ai_engine + ' ' + t('ai_banner_suffix');
  renderKPIs(); renderOpps();
  if(!isAutoPoll || !profileHydrated){ renderProfile(); profileHydrated = true; }
  renderTailor(); renderPrep(); renderTracker(); renderFunding();
  updateQueueStatus();
}
async function loadDash(isAutoPoll=false){
  const r = await fetch('/api/v1/dashboard');
  if(r.status===401){stopAutoPoll();document.getElementById('loginView').classList.remove('hidden');document.getElementById('appView').classList.add('hidden');return;}
  DATA = await r.json();
  document.getElementById('loginView').classList.add('hidden');
  document.getElementById('appView').classList.remove('hidden');
  renderAll(isAutoPoll);
}
function renderKPIs(){
  const k = DATA.kpis;
  const items = [
    [t('kpi_opps'), k.opportunities_count],
    [t('kpi_top'), k.top_matches_count],
    [t('kpi_funded'), k.funded_matches_count],
    [t('kpi_tailor'), k.tailoring_count],
    [t('kpi_prep'), k.interview_prep_count],
    [t('kpi_apps'), k.applications_count]
  ];
  document.getElementById('kpiGrid').innerHTML = items.map(x=>'<div class="kpi"><b>'+x[1]+'</b><span>'+esc(x[0])+'</span></div>').join('');
}
let RENDERED_OPPS = [];
function renderOpps(){
  const f = DATA.funnel || {raw_ingested:0,gate_qualified:0,ai_verdicts:0,scored_total:0};
  document.getElementById('funnelLine').textContent = t('funnel_fmt')(f);
  const disqRows = DATA.disqualified || [];
  const disqLbl = document.getElementById('showDisqLbl');
  if(disqLbl) disqLbl.textContent = t('show_disq')(disqRows.length);
  const showDisq = document.getElementById('showDisqChk') && document.getElementById('showDisqChk').checked;
  const locEl = document.getElementById('sweepLoc');
  if(!locEl.value && DATA.profile && DATA.profile.country){ locEl.value = DATA.profile.country; }
  const rows = showDisq ? (DATA.opportunities || []).concat(disqRows) : (DATA.opportunities || []);
  RENDERED_OPPS = rows;
  if(!rows.length){
    let hint = t('empty_opps_default');
    if(f.raw_ingested > 0 && f.gate_qualified === 0){
      hint = t('empty_opps_filtered')(f.raw_ingested);
    } else if(f.gate_qualified > 0 && f.scored_total === 0){
      hint = t('empty_opps_scoring')(f.gate_qualified);
    }
    document.getElementById('oppsTbl').innerHTML='<tr><td style="color:var(--dim)">'+esc(hint)+'</td></tr>';
    return;
  }
  let h = '<tr><th>'+esc(t('th_score'))+'</th><th>'+esc(t('th_role'))+'</th><th>'+esc(t('th_salary'))+'</th><th>'+esc(t('th_gaps'))+'</th><th>'+esc(t('th_actions'))+'</th></tr>';
  rows.forEach((o, idx) => {
    const fb = o.recently_funded ? '<span class="badge b-ok">FUNDED +5</span> ' : '';
    const tierCls = o.is_disqualified ? 'badge b-bad' : 'badge';
    h += '<tr><td><b>'+esc(o.final_score)+'</b><br><span class="'+tierCls+'">'+esc(o.fit_tier)+'</span></td>'
      + '<td>'+fb+'<b>'+esc(o.company)+'</b> — <a href="'+esc(o.url)+'" target="_blank" rel="noopener">'+esc(o.title)+'</a><br><span style="color:var(--dim)">'+esc(o.location)+' · '+esc(o.source)+' · '+esc(o.work_model_truth)+'</span><br><small>'+esc(o.fit_summary)+'</small></td>'
      + '<td>'+esc(o.salary_text)+'<br><small style="color:var(--dim)">'+esc(o.market_salary_context)+'</small></td>'
      + '<td><small>'+esc(o.missing_keywords_csv||t('none'))+'</small></td>'
      + '<td><div class="row">'
      + '<button class="sm" onclick="triageIdx('+idx+',\'shortlisted\')">Shortlist</button>'
      + '<button class="sm sec" onclick="triageIdx('+idx+',\'applied\')">Applied</button>'
      + '<button class="sm sec" onclick="triageIdx('+idx+',\'interview_booked\')">Interview</button>'
      + '<button class="sm sec" onclick="triageIdx('+idx+',\'hidden\')">Hide</button>'
      + '</div></td></tr>';
  });
  document.getElementById('oppsTbl').innerHTML = h;
}
function renderProfile(){
  const p = DATA.profile;
  if(!p) return;
  document.getElementById('p_country').value = p.country || 'Spain';
  document.getElementById('p_city').value = p.city || '';
  document.getElementById('p_cat').value = p.primary_category || '';
  document.getElementById('p_langs').value = p.spoken_languages_csv || 'English,Spanish';
  document.getElementById('p_t1').value = p.tier1_roles_csv || '';
  document.getElementById('p_t2').value = p.tier2_roles_csv || '';
  document.getElementById('p_core').value = p.core_skills_csv || '';
  document.getElementById('p_bonus').value = p.bonus_skills_csv || '';
  document.getElementById('p_reg').value = p.remote_regions_csv || '';
  document.getElementById('p_rej').value = p.reject_title_keywords_csv || '';
  document.getElementById('p_sal').value = p.min_salary || 0;
  document.getElementById('p_cur').value = p.currency || 'EUR';
  document.getElementById('p_rem').checked = !!p.allow_remote;
  document.getElementById('p_hyb').checked = !!p.allow_hybrid;
  document.getElementById('p_ons').checked = !!p.allow_onsite;
  document.getElementById('p_frl').checked = !!p.allow_freelance;
  document.getElementById('p_sum').value = p.cv_summary || '';
}
function renderTailor(){
  const rows = DATA.cv_tailoring || [];
  document.getElementById('tailorBox').innerHTML = rows.length ? rows.map(r=>'<div class="card"><b>'+esc(r.company)+' — '+esc(r.title)+'</b><br><small>'+esc(t('lbl_ats_kw'))+': '+esc(r.ats_keywords_to_add_csv)+'</small><p><b>'+esc(t('lbl_headline'))+':</b> '+esc(r.summary_headline)+'</p><p><b>'+esc(t('lbl_bullets'))+':</b> '+esc(r.bullet_rewrites)+'</p><p><b>'+esc(t('lbl_gaps'))+':</b> '+esc(r.gap_mitigation_plan)+'</p><p><b>'+esc(t('lbl_hook'))+':</b> '+esc(r.cover_note_hook)+'</p></div>').join('') : '<p style="color:var(--dim)">'+esc(t('empty_tailor'))+'</p>';
}
function renderPrep(){
  const rows = DATA.interview_prep || [];
  document.getElementById('prepBox').innerHTML = rows.length ? rows.map(r=>'<div class="card"><b>'+esc(r.company_name)+' — '+esc(r.role_title)+'</b><p><b>'+esc(t('lbl_tech_q'))+':</b> '+esc(r.technical_questions)+'</p><p><b>'+esc(t('lbl_beh_q'))+':</b> '+esc(r.behavioral_questions)+'</p><p><b>'+esc(t('lbl_gap_def'))+':</b> '+esc(r.gap_defense_strategy)+'</p><p><b>'+esc(t('lbl_sal_strat'))+':</b> '+esc(r.salary_negotiation_strategy)+'</p><p><b>'+esc(t('lbl_comp_res'))+':</b> '+esc(r.company_research_notes)+'</p></div>').join('') : '<p style="color:var(--dim)">'+esc(t('empty_prep'))+'</p>';
}
function renderTracker(){
  const apps = DATA.applications || [];
  document.getElementById('appsTbl').innerHTML = apps.length ? '<tr><th>'+esc(t('th_comp'))+'</th><th>'+esc(t('th_title'))+'</th><th>'+esc(t('th_status'))+'</th><th>'+esc(t('th_updated'))+'</th><th>'+esc(t('th_notes'))+'</th></tr>'+apps.map(a=>'<tr><td><b>'+esc(a.company_name)+'</b></td><td>'+esc(a.role_title)+'</td><td><span class="badge">'+esc(a.status)+'</span></td><td>'+esc(a.last_update_date)+'</td><td>'+esc(a.reason)+'</td></tr>').join('') : '<tr><td style="color:var(--dim)">'+esc(t('empty_apps'))+'</td></tr>';
  const fups = DATA.followups || [];
  document.getElementById('fupTbl').innerHTML = fups.length ? '<tr><th>'+esc(t('th_comp'))+'</th><th>'+esc(t('th_title'))+'</th><th>'+esc(t('th_status'))+'</th><th>'+esc(t('th_rec'))+'</th></tr>'+fups.map(f=>'<tr><td>'+esc(f.company_name)+'</td><td>'+esc(f.role_title)+'</td><td>'+esc(f.current_status)+'</td><td>'+esc(f.summary)+'</td></tr>').join('') : '<tr><td style="color:var(--dim)">'+esc(t('empty_fups'))+'</td></tr>';
}
function renderFunding(){
  const fs = DATA.funding_signals || [];
  document.getElementById('fundTbl').innerHTML = fs.length ? '<tr><th>'+esc(t('th_comp'))+'</th><th>'+esc(t('th_round'))+'</th><th>'+esc(t('th_amount'))+'</th><th>'+esc(t('th_ats'))+'</th><th>'+esc(t('th_source'))+'</th><th>'+esc(t('th_news'))+'</th></tr>'+fs.map(f=>'<tr><td><b>'+esc(f.company)+'</b></td><td><span class="badge b-ok">'+esc(f.round_type)+'</span></td><td>'+esc(f.amount_text)+'</td><td><code>'+esc(f.ats_hint_slug)+'</code></td><td>'+esc(f.source)+'</td><td><a href="'+esc(f.article_url)+'" target="_blank" rel="noopener">'+esc(f.article_title)+'</a></td></tr>').join('') : '<tr><td style="color:var(--dim)">'+esc(t('empty_funding'))+'</td></tr>';
}
async function saveProfile(){
  const t1 = document.getElementById('p_t1').value.trim();
  if(t1.length > 65 && !t1.includes(',')){
    setMsg(t('warn_t1_para'), false);
    return;
  }
  const body = {
    mode: 'privacy_strict',
    country: document.getElementById('p_country').value,
    city: document.getElementById('p_city').value,
    primary_category: document.getElementById('p_cat').value,
    spoken_languages_csv: document.getElementById('p_langs').value,
    tier1_roles_csv: t1,
    tier2_roles_csv: document.getElementById('p_t2').value,
    core_skills_csv: document.getElementById('p_core').value,
    bonus_skills_csv: document.getElementById('p_bonus').value,
    remote_regions_csv: document.getElementById('p_reg').value,
    reject_title_keywords_csv: document.getElementById('p_rej').value,
    min_salary: Number(document.getElementById('p_sal').value||0),
    currency: document.getElementById('p_cur').value,
    allow_remote: document.getElementById('p_rem').checked,
    allow_hybrid: document.getElementById('p_hyb').checked,
    allow_onsite: document.getElementById('p_ons').checked,
    allow_freelance: document.getElementById('p_frl').checked,
    cv_summary: document.getElementById('p_sum').value
  };
  const r = await fetch('/api/v1/profile',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
  const j = await r.json();
  setMsg(r.ok ? t('msg_profile_saved')(j.server_pii_redacted) : ('Error: '+j.error), r.ok);
  if(r.ok) setTimeout(loadDash, 800);
}
async function wipeProfile(){
  if(!confirm(t('confirm_wipe'))) return;
  const r = await fetch('/api/v1/profile/wipe',{method:'POST',headers:{'Content-Type':'application/json'},body:'{"confirm":true}'});
  setMsg(r.ok ? t('msg_wiped') : t('msg_wipe_err'), r.ok);
  if(r.ok) setTimeout(loadDash, 800);
}
async function runSweep(){
  let q = document.getElementById('sweepQ').value.trim();
  if(!q && DATA && DATA.profile){
    const roles = String(DATA.profile.tier1_roles_csv||'').split(',').map(s=>s.trim()).filter(s=>s && s.length<=40);
    const skills = String(DATA.profile.core_skills_csv||'').split(',').map(s=>s.trim()).filter(Boolean).slice(0,2);
    q = roles.length ? roles[0] : (String(DATA.profile.primary_category||'') + ' ' + skills.join(' ')).trim();
  }
  let loc = document.getElementById('sweepLoc').value.trim() || (DATA && DATA.profile && DATA.profile.country) || 'remote';
  if(['cualquiera','any','worldwide','global','anywhere','qualsiasi','ovunque','remoto'].includes(loc.toLowerCase())) loc = 'remote';
  const r = await fetch('/api/v1/sweep',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({sources_csv:'himalayas,remotive,arbeitnow,hiringcafe_mcp',search_query:q,location_filter:loc,max_per_source:15})});
  setMsg(r.ok ? t('msg_sweep_ok')(q, loc) : t('msg_sweep_err'), r.ok);
  if(r.ok){ sweepBusyUntil = Date.now() + 18000; updateQueueStatus(); setTimeout(()=>{ loadDash(true); }, 3500); }
}
let triageBusy = false;
async function runFundingSweep(){
  const r = await fetch('/api/v1/funding/sweep',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});
  setMsg(r.ok ? t('msg_funding_ok') : t('msg_funding_err'), r.ok);
  if(r.ok){ setTimeout(loadDash, 4000); setTimeout(loadDash, 10000); }
}
async function triageIdx(idx, action){
  if(triageBusy) return;
  const o = (RENDERED_OPPS && RENDERED_OPPS[idx]) ? RENDERED_OPPS[idx] : null;
  if(!o) return;
  triageBusy = true;
  try { await triage(o.job_id, o.url, o.company, o.title, action); }
  finally { setTimeout(()=>{ triageBusy = false; }, 1200); }
}
async function triage(job_id,url,company,title,action){
  setMsg(t('msg_triage_sending')(action, company), true);
  const r = await fetch('/api/v1/triage',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({job_id,url,company,title,action})});
  const j = await r.json().catch(()=>({}));
  if(r.ok){
    const extra = action==='shortlisted' ? t('extra_tailor') : (action==='interview_booked' ? t('extra_prep') : '');
    setMsg(t('msg_triage_ok')(action, company, extra), true);
    if(action==='shortlisted'){
      const prevTs = (DATA && DATA.cv_tailoring && DATA.cv_tailoring[0] && DATA.cv_tailoring[0].generated_at) || '';
      pendingCopilot = {kind:'tailor', prevTs, until: Date.now() + 210000};
      updateQueueStatus();
    } else if(action==='interview_booked'){
      const prevTs = (DATA && DATA.interview_prep && DATA.interview_prep[0] && DATA.interview_prep[0].prepared_at) || '';
      pendingCopilot = {kind:'prep', prevTs, until: Date.now() + 210000};
      updateQueueStatus();
    }
    setTimeout(()=>{ loadDash(true); }, 2500);
  } else {
    setMsg('Error: '+(j.error||r.status), false);
  }
}
applyLang();
loadDash();
</script>
</body>
</html>`
