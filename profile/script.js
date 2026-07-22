
/* ── 1. DATA ────────────────────────────────────────────────────── */
const profile = {
  personal: {
    name: "Pabasara Jayawickrama",
    title: "Software Engineer",
    location: " ",
    status: "available", // available | busy | offline
    experienceYears: 3,
    resumeUrl: "#",
    email: "kusumindapabasara@gmail.com",
    avatar: "assets/profile.jpg",
  },
  socials: [
    { name: "GitHub", url: "https://github.com/kpabasara12003", icon: "github" },
    { name: "LinkedIn", url: "https://linkedin.com", icon: "linkedin" },
    { name: "Portfolio", url: "https://alexrivera.design", icon: "globe" },
  ],
  typedStrings: [
  "Engineering scalable backend systems.",
  "Designing APIs that power modern applications.",
  "Building intelligent AI-driven solutions.",
  "Connecting systems through automation & integration.",
  "Exploring Cloud, Robotics & IoT technologies.",
],

about: {
  summary: `I'm a backend-focused Software Engineering undergraduate passionate about designing scalable software systems and intelligent applications. My work centers on backend development, RESTful APIs, system integrations, and database engineering using modern technologies such as ASP.NET Core, Python, and Go. I enjoy solving complex engineering challenges, exploring AI-powered systems, and building software that bridges cloud services, mobile applications, and real-world devices.`,

  focus: [
    "Backend Development & RESTful API Engineering",
    "System Design & Scalable Software Architecture",
    "Real-Time Systems & WebSocket Integration",
    "System Automation & Third-Party Integrations",
    "Cloud Deployment & Infrastructure",
    "SQL, NoSQL & Database Engineering",
    "Agentic AI & Retrieval-Augmented Generation (RAG)",
    "Flutter Mobile Backend Integration",
  ],

  interests: [
    "Artificial Intelligence",
    "Agentic AI",
    "Retrieval-Augmented Generation (RAG)",
    "Cloud Computing",
    "Distributed Systems",
    "Robotics",
    "Internet of Things (IoT)",
    "System Architecture",
    "Systems Thinking",
    "Emerging Technologies",
  ],

  values: [
    { icon: "cpu", label: "Systems Thinking" },
    { icon: "layers", label: "Scalable Architecture" },
    { icon: "database", label: "Data-Driven Engineering" },
    { icon: "network", label: "Integration & Automation" },
    { icon: "brain", label: "Continuous Learning" },
    { icon: "rocket", label: "Building Real-World Solutions" },
  ],
},
  skills: {
    backend: [
      { name: "ASP.NET Core", level: "Advanced" },
      { name: "Python", level: "Advanced" },
      { name: "PHP", level: "Advanced" },
      { name: "Go", level: "Advanced" },
      { name: "RESTful APIs", level: "Advanced" },
      { name: "WebSocket", level: "Intermediate" },
      { name: "System Integration", level: "Advanced" },
      { name: "System Automation", level: "Intermediate" },
    ],

    databases: [
      { name: "PostgreSQL", level: "Advanced" },
      { name: "Microsoft SQL Server", level: "Advanced" },
      { name: "MySQL", level: "Advanced" },
      { name: "NoSQL Databases", level: "Intermediate" },
      { name: "Database Design", level: "Advanced" },
    ],

    ai: [
      { name: "Retrieval-Augmented Generation (RAG)", level: "Intermediate" },
      { name: "Agentic AI", level: "Intermediate" },
      { name: "LLM Integration", level: "Intermediate" },
      { name: "Vector Databases", level: "Intermediate" },
    ],

    cloud: [
      { name: "Microsoft Azure", level: "Intermediate" },
      { name: "DigitalOcean", level: "Intermediate" },
      { name: "Linux (Ubuntu)", level: "Advanced" },
      { name: "Cloud Deployment", level: "Intermediate" },
      { name: "Docker", level: "Intermediate" },
    ],

    architecture: [
      { name: "System Design", level: "Advanced" },
      { name: "Software Architecture", level: "Advanced" },
      { name: "Scalable Systems", level: "Intermediate" },
      { name: "Distributed Systems", level: "Intermediate" },
    ],

    tools: [
      { name: "Git & GitHub", level: "Advanced" },
      { name: "Swagger / OpenAPI", level: "Advanced" },
      { name: "Postman", level: "Advanced" },
      { name: "VS Code", level: "Advanced" },
      { name: "Visual Studio", level: "Advanced" },
      { name: "GitHub Actions", level: "Intermediate" },
    ],
  },
  projects: [
    {
      title: "Aura Design System",
      description: "A comprehensive component library powering 4 SaaS products. Built 80+ accessible primitives with full Figma token coverage.",
      tags: ["Design System", "React", "TypeScript"],
      type: "Design System",
      link: "#",
      icon: "palette",
    },
    {
      title: "FlowBoard",
      description: "A real-time project management dashboard with live collaboration, drag-and-drop, and customizable Kanban views.",
      tags: ["Next.js", "GSAP", "WebSocket"],
      type: "Web App",
      link: "#",
      icon: "layout-dashboard",
    },
    {
      title: "Motion Toolkit",
      description: "Open source library of 40+ GSAP and CSS animation presets for React. 2k+ GitHub stars.",
      tags: ["Open Source", "Animation", "React"],
      type: "Library",
      link: "#",
      icon: "sparkles",
    },
    {
      title: "Aria Kit",
      description: "Headless, fully accessible UI primitives for React with zero styling dependencies.",
      tags: ["Accessibility", "React", "Headless UI"],
      type: "Library",
      link: "#",
      icon: "code-2",
    },
  ],
  experience: [
    {
      role: "Senior UI/UX Frontend Engineer",
      company: "Vercel",
      duration: "2022 — Present",
      description:
        "Architected the design system powering vercel.com. Improved design-to-code handoff by 60% and reduced LCP by 1.4s through advanced performance optimizations.",
    },
    {
      role: "Frontend Engineer",
      company: "Linear",
      duration: "2020 — 2022",
      description:
        "Crafted fluid, keyboard-first UI for Linear's issue management platform. Led motion design implementation for all interactive transitions.",
    },
    {
      role: "UI Developer",
      company: "Stripe",
      duration: "2018 — 2020",
      description:
        "Built and maintained the Stripe Dashboard's component library. Shipped several revenue-critical analytics views used by millions of merchants.",
    },
  ],

  footer: "© 2026 Pabasara Jayawickrama. Designed & built with intention.",
};

/* ── 2. DOM HELPERS ─────────────────────────────────────────────── */
const $ = (sel, el = document) => el.querySelector(sel);
const $$ = (sel, el = document) => Array.from(el.querySelectorAll(sel));

/* ── 3. UTILITIES ───────────────────────────────────────────────── */
const prefersReducedMotion = () => window.matchMedia("(prefers-reduced-motion: reduce)").matches;
const prefersDark = () => window.matchMedia("(prefers-color-scheme: dark)").matches;

const animateCounter = (el, target, duration = 1400) => {
  if (prefersReducedMotion()) { el.textContent = target + (el.dataset.suffix || ""); return; }
  const start = performance.now();
  const from = Number(el.textContent.replace(/\D/g, "")) || 0;
  const step = (now) => {
    const p = Math.min((now - start) / duration, 1);
    const eased = 1 - Math.pow(1 - p, 4);
    const val = Math.round(from + (target - from) * eased);
    el.textContent = val.toLocaleString() + (el.dataset.suffix || "");
    if (p < 1) requestAnimationFrame(step);
  };
  requestAnimationFrame(step);
};

/* ── 4. THEME ───────────────────────────────────────────────────── */
function initTheme() {
  const html = document.documentElement;
  const toggles = [$("#theme-toggle"), $("#mobile-theme-toggle")];

  const set = (dark) => {
    html.classList.toggle("dark", dark);
    html.classList.toggle("light", !dark);
    localStorage.setItem("theme", dark ? "dark" : "light");
  };

  const stored = localStorage.getItem("theme");
  set(stored ? stored === "dark" : prefersDark());

  const onToggle = () => {
    const goingLight = html.classList.contains("dark");
    if (!prefersReducedMotion()) {
      gsap.fromTo("#app", { opacity: 0.85 }, { opacity: 1, duration: 0.4, ease: "power2.out" });
    }
    set(!goingLight);
  };

  toggles.forEach(t => t?.addEventListener("click", onToggle));
}

/* ── 5. TOAST ───────────────────────────────────────────────────── */
function showToast(message, icon = "check-circle-2") {
  const toast = $("#toast");
  toast.innerHTML = `<i data-lucide="${icon}" class="w-4 h-4 text-primary"></i><span>${message}</span>`;
  lucide.createIcons({ nodes: [toast] });
  toast.classList.add("show");
  setTimeout(() => toast.classList.remove("show"), 2000);
}

/* ── 6. COPY EMAIL ──────────────────────────────────────────────── */
function initCopyEmail() {
  $("#btn-email")?.addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(profile.personal.email);
      showToast("Email copied!");
    } catch {
      showToast("Copied!");
    }
  });
}

/* ── 7. SPARKLE CURSOR ──────────────────────────────────────────── */
function initSparkle() {
  if (prefersReducedMotion() || window.matchMedia("(hover: none)").matches) return;

  const canvas = $("#sparkle-canvas");
  const ctx = canvas.getContext("2d");
  let W = canvas.width = window.innerWidth;
  let H = canvas.height = window.innerHeight;

  window.addEventListener("resize", () => {
    W = canvas.width = window.innerWidth;
    H = canvas.height = window.innerHeight;
  });

  const particles = [];
  let mouse = { x: -999, y: -999 };

  window.addEventListener("mousemove", (e) => {
    mouse.x = e.clientX;
    mouse.y = e.clientY;
    // spawn 2 particles per move
    for (let i = 0; i < 2; i++) {
      const isDark = document.documentElement.classList.contains("dark");
      particles.push({
        x: mouse.x + (Math.random() - 0.5) * 16,
        y: mouse.y + (Math.random() - 0.5) * 16,
        size: Math.random() * 3 + 1,
        life: 1,
        decay: Math.random() * 0.04 + 0.025,
        vx: (Math.random() - 0.5) * 1.5,
        vy: -Math.random() * 1.5 - 0.5,
        color: isDark
          ? `hsl(${38 + Math.random() * 20}, 95%, ${60 + Math.random() * 20}%)`
          : `hsl(${30 + Math.random() * 20}, 90%, ${45 + Math.random() * 15}%)`,
      });
    }
    if (particles.length > 160) particles.splice(0, particles.length - 160);
  });

  const draw = () => {
    ctx.clearRect(0, 0, W, H);
    for (let i = particles.length - 1; i >= 0; i--) {
      const p = particles[i];
      p.life -= p.decay;
      p.x += p.vx;
      p.y += p.vy;
      p.size *= 0.97;
      if (p.life <= 0 || p.size < 0.3) { particles.splice(i, 1); continue; }
      ctx.save();
      ctx.globalAlpha = p.life * 0.8;
      ctx.fillStyle = p.color;
      ctx.shadowColor = p.color;
      ctx.shadowBlur = 6;
      ctx.beginPath();
      ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2);
      ctx.fill();
      ctx.restore();
    }
    requestAnimationFrame(draw);
  };
  draw();
}

/* ── 8. RENDER ──────────────────────────────────────────────────── */
function renderProfile() {
  const p = profile.personal;
  $("#profile-name").textContent = p.name;
  $("#profile-title").textContent = `${p.title}  ·  ${p.location}`;

  const img = $("#profile-img");
  img.src = p.avatar;
  img.onerror = () => {
    img.classList.add("hidden");
    const fb = $("#profile-img-fallback");
    fb.classList.remove("hidden");
    fb.style.display = "flex";
    lucide.createIcons();
  };

  $("#btn-resume").href = p.resumeUrl;
  const gh = profile.socials.find(s => s.name === "GitHub");
  const li = profile.socials.find(s => s.name === "LinkedIn");
  const dr = profile.socials.find(s => s.name === "Dribbble");
  if (gh) $("#btn-github").href = gh.url;
  if (li) $("#btn-linkedin").href = li.url;
  if (dr) $("#btn-dribbble").href = dr.url;

  // Status dot and badge
  const status = $("#status-indicator");
  const badge = $("#status-badge");
  const statusMap = {
    available: { cls: "bg-emerald-500", label: "Available for work" },
    busy: { cls: "bg-amber-500", label: "Currently busy" },
    offline: { cls: "bg-gray-400", label: "Offline" },
  };
  const st = statusMap[p.status] || statusMap.available;
  status.className = `absolute -bottom-1 -right-1 w-5 h-5 rounded-full border-2 ${st.cls}`;
  status.style.borderColor = "var(--bg)";
  badge.textContent = st.label;
}

function renderAboutTeaser() {
  $("#about-teaser").textContent = profile.about.summary;
}

function renderSkillsPreview() {
  const container = $("#skills-preview");
  if (!container || !profile?.skills) return;

  container.innerHTML = "";

  // Flatten all skills into a single array and grab the top 5
  const allSkills = Object.values(profile.skills).flat();
  
  allSkills.slice(0, 5).forEach(s => {
    const span = document.createElement("span");
    span.className = "skill-pill";
    span.textContent = s.name;
    container.appendChild(span);
  });
}

function renderProjectsPreview() {
  const container = $("#projects-preview");
  profile.projects.slice(0, 2).forEach(proj => {
    const div = document.createElement("div");
    div.className = "flex items-center justify-between gap-2";
    div.innerHTML = `
      <span class="text-sm font-medium truncate">${proj.title}</span>
      <span class="text-[11px] font-semibold px-2 py-0.5 rounded-full shrink-0" style="background: var(--primary-dim); color: var(--primary); border: 1px solid var(--primary-border)">${proj.type}</span>`;
    container.appendChild(div);
  });
}

function renderExperiencePreview() {
  const container = $("#experience-preview");
  profile.experience.slice(0, 2).forEach(exp => {
    const div = document.createElement("div");
    div.className = "flex items-baseline justify-between gap-2";
    div.innerHTML = `<span class="text-sm font-medium truncate">${exp.role}</span><span class="text-xs text-gray-500 shrink-0">${exp.company}</span>`;
    container.appendChild(div);
  });
}

function renderContactPreview() {
  const container = $("#contact-preview");
  profile.socials.forEach(s => {
    const a = document.createElement("a");
    a.href = s.url;
    a.target = "_blank";
    a.className = "btn-secondary";
    a.setAttribute("aria-label", s.name);
    a.innerHTML = `<i data-lucide="${s.icon}" class="w-4 h-4"></i>`;
    container.appendChild(a);
  });
}



function renderFooter() {
  $("#footer-copy").textContent = profile.footer;
}

/* ── 9. PANEL BUILDERS ──────────────────────────────────────────── */
function buildAbout() {
  const a = profile.about;
  const values = a.values.map(v => `
    <div class="flex items-center gap-3 p-3 rounded-xl" style="background: var(--primary-dim); border: 1px solid var(--primary-border)">
      <div class="w-8 h-8 rounded-lg flex items-center justify-center shrink-0" style="background: var(--card-bg)">
        <i data-lucide="${v.icon}" class="w-4 h-4 text-primary"></i>
      </div>
      <span class="text-sm font-medium">${v.label}</span>
    </div>`).join("");

  const focus = a.focus.map(f => `
    <li class="flex items-start gap-2 text-sm text-gray-300">
      <i data-lucide="chevron-right" class="w-4 h-4 text-primary mt-0.5 shrink-0"></i>${f}
    </li>`).join("");

  const interests = a.interests.map(i => `<span class="skill-pill">${i}</span>`).join("");

  return `
    <div class="space-y-6">
      <p class="text-gray-300 leading-relaxed text-sm md:text-base">${a.summary}</p>
      <div class="grid grid-cols-2 gap-2">${values}</div>
      <div>
        <div class="panel-section-label">Current Focus</div>
        <ul class="space-y-2">${focus}</ul>
      </div>
      <div>
        <div class="panel-section-label">Interests</div>
        <div class="flex flex-wrap gap-2">${interests}</div>
      </div>
    </div>`;
}

function buildSkills() {
  // Safe guard: check if profile or skills exists
  if (typeof profile === "undefined" || !profile?.skills) {
    console.warn("buildSkills: profile or profile.skills is missing");
    return `<div class="p-4 text-sm opacity-50">No skills available</div>`;
  }

  const cats = profile.skills;

  // Level color mapping with fallback support
  const getLevelColor = (level) => {
    switch (level) {
      case "Expert":
        return "#10b981"; // Emerald green
      case "Advanced":
        return "var(--primary, #3b82f6)"; // Fallback blue if CSS var is missing
      case "Intermediate":
        return "var(--secondary, #f59e0b)"; // Fallback amber
      case "Beginner":
        return "#9ca3af"; // Gray
      default:
        return "#6b7280";
    }
  };

  const renderCategory = (title, items = [], pillClass = "") => {
    if (!Array.isArray(items) || items.length === 0) return "";

    const pills = items.map(s => `
      <div class="flex items-center justify-between p-3 rounded-lg" style="background: var(--card-bg, #1f2937); border: 1px solid var(--card-border, #374151)">
        <span class="text-sm font-medium ${pillClass}">${s.name || ''}</span>
        <span class="text-[10px] font-bold uppercase tracking-wider" style="color: ${getLevelColor(s.level)}">${s.level || ''}</span>
      </div>`).join("");

    return `
      <div>
        <div class="panel-section-label">${title}</div>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">${pills}</div>
      </div>`;
  };

  return `
    <div class="space-y-6">
      ${renderCategory("Backend Engineering", cats.backend)}
      ${renderCategory("Databases & Storage", cats.databases)}
      ${renderCategory("AI & LLMs", cats.ai)}
      ${renderCategory("Cloud & Infrastructure", cats.cloud)}
      ${renderCategory("Software Architecture", cats.architecture)}
      ${renderCategory("Tools & Environment", cats.tools)}
    </div>`;
}

function buildProjects() {
  const cards = profile.projects.map(proj => `
    <div class="project-card">
      <div class="flex items-start gap-3 mb-3">
        <div class="w-10 h-10 rounded-lg flex items-center justify-center shrink-0" style="background: var(--primary-dim); border: 1px solid var(--primary-border)">
          <i data-lucide="${proj.icon}" class="w-5 h-5 text-primary"></i>
        </div>
        <div class="flex-1 min-w-0">
          <div class="flex items-center justify-between gap-2">
            <h3 class="font-display font-semibold text-base">${proj.title}</h3>
            <span class="project-badge shrink-0">${proj.type}</span>
          </div>
        </div>
      </div>
      <p class="text-sm text-gray-400 leading-relaxed mb-3">${proj.description}</p>
      <div class="flex flex-wrap gap-2 mb-3">
        ${proj.tags.map(t => `<span class="skill-pill">${t}</span>`).join("")}
      </div>
      <a href="${proj.link}" target="_blank" class="inline-flex items-center gap-1.5 text-xs font-semibold text-primary hover:underline">
        <i data-lucide="external-link" class="w-3.5 h-3.5"></i>View Project
      </a>
    </div>`).join("");

  return `<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">${cards}</div>`;
}

function buildExperience() {
  return `
    <div class="space-y-0">
      ${profile.experience.map(exp => `
        <div class="timeline-item pb-7">
          <div class="flex flex-col sm:flex-row sm:items-baseline justify-between gap-1">
            <h3 class="font-display font-semibold text-base">${exp.role}</h3>
            <span class="text-xs font-semibold text-primary">${exp.duration}</span>
          </div>
          <p class="text-sm font-medium mb-2" style="color: var(--text-faint)">${exp.company}</p>
          <p class="text-sm text-gray-300 leading-relaxed">${exp.description}</p>
        </div>`).join("")}
    </div>`;
}



function buildContact() {
  const socials = profile.socials.map(s => `
    <a href="${s.url}" target="_blank" class="glass rounded-xl p-4 flex items-center gap-3 group" style="transition: border-color 0.2s; border: 1px solid var(--card-border)" onmouseover="this.style.borderColor='var(--primary-border)'" onmouseout="this.style.borderColor='var(--card-border)'">
      <div class="w-10 h-10 rounded-lg flex items-center justify-center group-hover:scale-105 transition-transform" style="background: var(--primary-dim); border: 1px solid var(--primary-border)">
        <i data-lucide="${s.icon}" class="w-5 h-5 text-primary"></i>
      </div>
      <div class="min-w-0">
        <div class="text-xs" style="color: var(--text-faint)">${s.name}</div>
        <div class="text-sm font-medium truncate">${s.url.replace(/^https?:\/\//, "")}</div>
      </div>
    </a>`).join("");

  return `
    <div class="space-y-5">
      <p class="text-gray-300 text-sm md:text-base leading-relaxed">
        I'm always open to interesting product collaborations, design system conversations, or exciting new challenges. Let's create something remarkable.
      </p>
      <a href="mailto:${profile.personal.email}" class="flex items-center gap-3 p-4 rounded-xl group" style="background: var(--primary-dim); border: 1px solid var(--primary-border); transition: box-shadow 0.2s ease" onmouseover="this.style.boxShadow='0 0 24px var(--primary-glow)'" onmouseout="this.style.boxShadow='none'">
        <div class="w-10 h-10 rounded-lg flex items-center justify-center shrink-0" style="background: var(--primary); ">
          <i data-lucide="mail" class="w-5 h-5" style="color: #fff"></i>
        </div>
        <div>
          <div class="text-xs font-semibold uppercase tracking-wider" style="color: var(--primary)">Email</div>
          <div class="text-sm font-medium">${profile.personal.email}</div>
        </div>
        <i data-lucide="arrow-right" class="w-4 h-4 text-primary ml-auto group-hover:translate-x-1 transition-transform"></i>
      </a>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">${socials}</div>
    </div>`;
}

const panelContent = {
  about: { title: "About Me", body: buildAbout },
  skills: { title: "Skills", body: buildSkills },
  projects: { title: "Projects", body: buildProjects },
  experience: { title: "Experience", body: buildExperience },

  contact: { title: "Contact", body: buildContact },
};

/* ── 10. PANEL LOGIC ────────────────────────────────────────────── */
function initPanel() {
  const backdrop = $("#panel-backdrop");
  const panel = $("#detail-panel");
  const title = $("#panel-title");
  const body = $("#panel-body");
  const closeBtn = $("#panel-close");
  const focusableSel = 'a[href], button, [tabindex]:not([tabindex="-1"])';

  let currentCard = null;
  let lastFocus = null;

  const open = (key) => {
    const def = panelContent[key];
    if (!def) return;
    lastFocus = document.activeElement;
    currentCard = key;
    title.textContent = def.title;
    body.innerHTML = def.body();
    lucide.createIcons({ nodes: [panel] });

    backdrop.classList.add("open");
    panel.classList.add("open");
    document.body.style.overflow = "hidden";

    if (!prefersReducedMotion()) {
      gsap.from("#panel-body > *", {
        y: 20, opacity: 0, duration: 0.45, stagger: 0.07, ease: "power3.out"
      });
    }

    requestAnimationFrame(() => { panel.setAttribute("tabindex", "-1"); panel.focus(); });
  };

  const close = () => {
    backdrop.classList.remove("open");
    panel.classList.remove("open");
    document.body.style.overflow = "";
    currentCard = null;
    if (lastFocus) lastFocus.focus();
  };

  const trapFocus = (e) => {
    if (e.key !== "Tab" || !currentCard) return;
    const focusable = $$(focusableSel, panel);
    if (!focusable.length) { e.preventDefault(); return; }
    const first = focusable[0];
    const last = focusable[focusable.length - 1];
    if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); }
    else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
  };
  panel.addEventListener("keydown", trapFocus);

  $$("[data-card]").forEach(el => {
    const key = el.dataset.card;
    if (!panelContent[key]) return;
    el.addEventListener("click", (e) => { e.preventDefault?.(); e.stopPropagation?.(); open(key); });
    el.addEventListener("keydown", (e) => {
      if (e.key === "Enter" || e.key === " ") { e.preventDefault(); open(key); }
    });
  });

  closeBtn.addEventListener("click", close);
  backdrop.addEventListener("click", close);
  document.addEventListener("keydown", (e) => { if (e.key === "Escape" && currentCard) close(); });
}

/* ── 11. MOBILE MENU ────────────────────────────────────────────── */
function initMobileMenu() {
  const menu = $("#mobile-menu");
  const openBtn = $("#mobile-menu-toggle");
  const closeBtn = $("#mobile-menu-close");

  const open = () => { menu.classList.add("open"); menu.setAttribute("aria-hidden", "false"); };
  const close = () => { menu.classList.remove("open"); menu.setAttribute("aria-hidden", "true"); };

  openBtn?.addEventListener("click", open);
  closeBtn?.addEventListener("click", close);
  menu?.addEventListener("click", (e) => { if (e.target === menu) close(); });
  $$('[data-card][class*="mobile-nav-item"]').forEach(el => el.addEventListener("click", close));
}

/* ── 12. TYPED.JS ───────────────────────────────────────────────── */
function initTyped() {
  if (!$("#typed-text")) return;
  new Typed("#typed-text", {
    strings: profile.typedStrings,
    typeSpeed: 40,
    backSpeed: 25,
    backDelay: 2000,
    startDelay: 700,
    loop: true,
    showCursor: true,
    cursorChar: "|",
    smartBackspace: true,
  });
}

/* ── 13. GSAP ANIMATIONS ────────────────────────────────────────── */
function initAnimations() {
  if (prefersReducedMotion()) {
    $$(".reveal-up, .reveal-fade").forEach(el => { el.style.opacity = 1; el.style.transform = "none"; });
    return;
  }

  const tl = gsap.timeline({ defaults: { ease: "power3.out" } });

  tl.fromTo("#bg-layer", { opacity: 0 }, { opacity: 1, duration: 1.4 })
    .fromTo("#sidebar", { x: -28, opacity: 0 }, { x: 0, opacity: 1, duration: 0.7 }, "-=1.0")
    .fromTo("#profile-card",
      { y: 48, opacity: 0, scale: 0.94 },
      { y: 0, opacity: 1, scale: 1, duration: 1.0 },
      "-=0.7"
    )
    .fromTo(".dashboard-card",
      { y: 28, opacity: 0, scale: 0.96 },
      { y: 0, opacity: 1, scale: 1, duration: 0.65, stagger: 0.08 },
      "-=0.6"
    )
    .fromTo("footer",
      { opacity: 0 },
      { opacity: 1, duration: 0.5 },
      "-=0.3"
    );
}

/* ── 14. CARD MOUSE SPOTLIGHT ───────────────────────────────────── */
function initCardSpotlight() {
  $$(".dashboard-card").forEach(card => {
    card.addEventListener("mousemove", (e) => {
      const rect = card.getBoundingClientRect();
      const x = ((e.clientX - rect.left) / rect.width) * 100;
      const y = ((e.clientY - rect.top) / rect.height) * 100;
      card.style.setProperty("--mouse-x", x + "%");
      card.style.setProperty("--mouse-y", y + "%");
    });
  });
}

/* ── 15. TILT ───────────────────────────────────────────────────── */
function initTilt() {
  const el = $("#profile-card");
  if (!el || prefersReducedMotion() || window.innerWidth < 768) return;
  VanillaTilt.init(el, { max: 5, speed: 500, glare: true, "max-glare": 0.08, scale: 1.015 });
}

/* ── 16. PARALLAX ───────────────────────────────────────────────── */
function initParallax() {
  if (prefersReducedMotion() || window.matchMedia("(hover: none)").matches) return;
  const layer = $("#bg-layer");
  let ticking = false;
  window.addEventListener("mousemove", (e) => {
    if (ticking) return;
    ticking = true;
    requestAnimationFrame(() => {
      const x = (e.clientX / window.innerWidth - 0.5) * -14;
      const y = (e.clientY / window.innerHeight - 0.5) * -14;
      layer.style.transform = `translate(${x}px, ${y}px) scale(1.025)`;
      ticking = false;
    });
  });
}

/* ── 17. BOOTSTRAP ──────────────────────────────────────────────── */
function initAll() {
  initTheme();
  renderProfile();
  renderAboutTeaser();
  renderSkillsPreview();
  renderExperiencePreview();
  renderProjectsPreview();
  renderContactPreview();

  renderFooter();
  lucide.createIcons();
  initCopyEmail();
  initPanel();
  initMobileMenu();
  initTyped();
  initAnimations();
  initTilt();
  initParallax();
  initSparkle();
  initCardSpotlight();

  // Counter animation
  if (!prefersReducedMotion()) {
    setTimeout(() => {
      $$("[data-target]").forEach(el => animateCounter(el, Number(el.dataset.target), 1400));
    }, 900);
  } else {
    $$("[data-target]").forEach(el => {
      el.textContent = Number(el.dataset.target).toLocaleString() + (el.dataset.suffix || "");
    });
  }
}

if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", initAll);
} else {
  initAll();
}
