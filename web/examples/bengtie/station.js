(() => {
  'use strict';

  const labels = {
    'zh-CN': {
      brand: '崩铁', skip: '跳到内容', nav: '站内导航', overview: '总览', courses: '课程', columns: '专栏',
      setting: '设置', nativeHome: '原版首页', latest: '最新动态', refresh: '刷新', write: '发长文',
      more: '更多动态', projects: '开源项目', projectDirectory: '项目目录', nativeOpen: '在原版站点浏览',
      back: '返回', details: '内容详情', combined: '动态与项目', forum: '广场', start: '社区总览',
      unavailable: '暂时无法加载内容，请重试。', missingHost: '请在星屿设置中启用这套前端以读取社区内容。',
      downloadOnly: '请从原版站点打开这项功能。', loading: '正在加载…', empty: '这里暂时没有公开内容。',
      untitled: '未命名内容', post: '动态', likes: (count) => `${count} 个赞`, comments: (count) => `${count} 条评论`,
    },
    en: {
      brand: '崩铁', skip: 'Skip to content', nav: 'Station navigation', overview: 'Overview', courses: 'Courses', columns: 'Columns',
      setting: 'Settings', nativeHome: 'Standard home', latest: 'Latest posts', refresh: 'Refresh', write: 'Write an article',
      more: 'More posts', projects: 'Open-source projects', projectDirectory: 'Project directory', nativeOpen: 'Open in the standard site',
      back: 'Go back', details: 'Content details', combined: 'Posts and projects', forum: 'Forum', start: 'Community overview',
      unavailable: 'Content is temporarily unavailable. Try again.', missingHost: 'Enable this frontend in Starisle settings to see community content.',
      downloadOnly: 'Open this feature in the standard site.', loading: 'Loading…', empty: 'There is no public content here yet.',
      untitled: 'Untitled', post: 'Post', likes: (count) => `${count} likes`, comments: (count) => `${count} comments`,
    },
  };

  const get = (id) => document.getElementById(id);
  const layouts = { home: get('home'), catalogue: get('catalogue'), detail: get('details') };
  const limits = { posts: 8, projects: 5, courses: 20, columns: 20 };
  const detailList = { post: 'posts', project: 'projects', course: 'courses', column: 'columns' };
  const kindOfList = { posts: 'post', projects: 'project', courses: 'course', columns: 'column' };
  const lists = new Map();
  const requests = new Map();
  let key = 0;
  let locale = 'zh-CN';
  let sections = null;
  let detailRequest = 0;

  function message(name) {
    return labels[locale][name];
  }

  function element(tag, className = '', text = '') {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text) node.textContent = text;
    return node;
  }

  function information(target, name) {
    target.replaceChildren(element('p', 'status', message(name)));
  }

  function setNotice(name = '') {
    get('bridge-status').textContent = name ? message(name) : '';
    get('bridge-status').hidden = !name;
  }

  function native(page, id) {
    if (window.parent === window) {
      setNotice('downloadOnly');
      return;
    }
    const packet = { type: 'websitecore:navigate', page };
    if (id) packet.params = { id };
    window.parent.postMessage(packet, '*');
  }

  function request(action, params) {
    if (window.parent === window) return Promise.reject(new Error('parent unavailable'));
    const id = `station-${++key}`;
    const packet = { type: 'websitecore:request', id, action };
    if (params) packet.params = params;
    return new Promise((resolve, reject) => {
      const timer = window.setTimeout(() => {
        requests.delete(id);
        reject(new Error('request expired'));
      }, 12000);
      requests.set(id, { resolve, reject, timer });
      window.parent.postMessage(packet, '*');
    });
  }

  window.addEventListener('message', (event) => {
    if (event.source !== window.parent || window.parent === window) return;
    const data = event.data;
    if (data?.type !== 'websitecore:response' || typeof data.id !== 'string') return;
    const pending = requests.get(data.id);
    if (!pending) return;
    requests.delete(data.id);
    window.clearTimeout(pending.timer);
    if (data.error) pending.reject(new Error('request failed'));
    else pending.resolve(data.data);
  });

  function localize() {
    document.documentElement.lang = locale;
    document.title = message('brand');
    document.querySelector('.nav').setAttribute('aria-label', message('nav'));
    get('details').setAttribute('aria-label', message('details'));
    for (const node of document.querySelectorAll('[data-text]')) {
      node.textContent = message(node.dataset.text);
    }
  }

  function route() {
    const path = window.location.hash.slice(1);
    if ((path === 'courses' || path === 'columns') && sections?.[path]) return { section: path };
    const match = /^(post|project|course|column)\/([1-9]\d*)$/.exec(path);
    if (match) {
      const [, action, rawId] = match;
      const id = Number(rawId);
      if (Number.isSafeInteger(id) && sections?.[detailList[action]]) return { action, id };
    }
    return { section: 'home' };
  }

  function setHomeSections() {
    const { posts, projects } = sections;
    get('dispatch-panel').hidden = !posts;
    get('projects-panel').hidden = !projects;
    get('jump-projects').hidden = !posts || !projects;
    get('home-layout').classList.toggle('has-projects', posts && projects);
    const title = posts && projects ? 'combined' : posts ? 'forum' : projects ? 'projectDirectory' : 'start';
    get('main-heading').textContent = message(title);
    for (const link of document.querySelectorAll('[data-route]')) {
      link.hidden = link.dataset.route !== 'home' && sections[link.dataset.route] !== true;
    }
  }

  function meta(item) {
    const container = element('span', 'item-meta');
    if (typeof item.author === 'string' && item.author.trim()) container.append(element('span', '', item.author));
    if (Number.isFinite(item.created_on) && item.created_on > 0) {
      const date = new Date(item.created_on * 1000);
      if (!Number.isNaN(date.valueOf())) {
        const time = element('time', '', new Intl.DateTimeFormat(locale, { month: 'short', day: 'numeric' }).format(date));
        time.dateTime = date.toISOString();
        container.append(time);
      }
    }
    if (Number.isFinite(item.likes)) container.append(element('span', '', message('likes')(item.likes)));
    if (Number.isFinite(item.comments)) container.append(element('span', '', message('comments')(item.comments)));
    return container;
  }

  function itemRow(kind, item) {
    const row = element('article', 'item');
    const heading = element('h3', 'item-title');
    const summary = typeof item.summary === 'string' ? item.summary : '';
    const suppliedTitle = typeof item.title === 'string' ? item.title.trim() : '';
    const firstLine = summary.split('\n').find((line) => line.trim())?.trim() || '';
    const title = suppliedTitle || (kind === 'post' && firstLine.length <= 100 && firstLine) || message(kind === 'post' ? 'post' : 'untitled');
    const excerpt = !suppliedTitle && kind === 'post' && title === firstLine
      ? summary.trimStart().slice(firstLine.length).trim() : summary;
    const link = element('a', 'item-open');
    link.href = `#${kind}/${item.id}`;
    const body = element('div', 'ticket-body');
    heading.textContent = title;
    body.append(heading);
    if (excerpt && excerpt !== title) {
      body.append(element('p', 'item-summary', excerpt));
    }
    const footer = element('div', 'ticket-footer');
    const itemMeta = meta(item);
    if (itemMeta.childElementCount) footer.append(itemMeta);
    link.append(body, footer);
    row.append(link);
    return row;
  }

  function listState(name) {
    if (!lists.has(name)) lists.set(name, { items: [], page: 0, total: 0, loading: false, failed: false });
    return lists.get(name);
  }

  function renderList(name) {
    if ((name === 'courses' || name === 'columns') && route().section !== name) return;
    const state = listState(name);
    const target = get(name === 'posts' ? 'feed' : name === 'projects' ? 'projects' : 'catalogue-items');
    if (state.items.length) {
      target.replaceChildren(...state.items.map((item) => itemRow(kindOfList[name], item)));
      if (state.failed) target.append(element('p', 'status', message('unavailable')));
    } else {
      information(target, state.failed ? 'unavailable' : state.loading || !state.page ? 'loading' : 'empty');
    }
    target.setAttribute('aria-busy', String(state.loading));
    if (name === 'posts') {
      get('refresh').disabled = state.loading;
      get('more').hidden = state.items.length >= state.total;
      get('more').disabled = state.loading;
    }
  }

  async function loadList(name, reset = false) {
    if (!sections?.[name]) return;
    const state = listState(name);
    if (state.loading) return;
    state.loading = true;
    state.failed = false;
    renderList(name);
    try {
      const page = reset ? 1 : state.page + 1;
      const data = await request(name, { page, limit: limits[name] });
      if (!Array.isArray(data?.items) || !Number.isSafeInteger(data.total) || data.total < 0) throw new Error('invalid list');
      const seen = new Map((reset ? [] : state.items).map((item) => [item.id, item]));
      for (const item of data.items) {
        if (Number.isSafeInteger(item?.id) && item.id > 0) seen.set(item.id, item);
      }
      state.items = [...seen.values()];
      state.page = page;
      state.total = data.items.length ? data.total : state.items.length;
    } catch {
      state.failed = true;
    } finally {
      state.loading = false;
      renderList(name);
    }
  }

  function setPage(active) {
    for (const [name, view] of Object.entries(layouts)) view.hidden = name !== active;
    for (const link of document.querySelectorAll('[data-route]')) {
      const current = route();
      const target = current.section || (current.action === 'course' ? 'courses' : current.action === 'column' ? 'columns' : 'home');
      if (link.dataset.route === target) link.setAttribute('aria-current', 'page');
      else link.removeAttribute('aria-current');
    }
  }

  async function showDetail(action, id) {
    const serial = ++detailRequest;
    const target = get('detail-content');
    const returnRoute = action === 'course' ? 'courses' : action === 'column' ? 'columns' : 'home';
    get('detail-return').href = `#${returnRoute}`;
    const nativePage = action === 'column' ? 'columns' : action;
    get('detail-native').onclick = () => native(nativePage, id);
    information(target, 'loading');
    try {
      const data = await request(action, { id });
      if (serial !== detailRequest) return;
      if (data?.id !== id) throw new Error('invalid detail');
      const header = element('h1', '', typeof data.title === 'string' && data.title.trim() ? data.title : message(action === 'post' ? 'post' : 'untitled'));
      const body = element('p', 'detail-summary', typeof data.summary === 'string' && data.summary !== data.title ? data.summary : '');
      target.replaceChildren(header, meta(data), body);
    } catch {
      if (serial === detailRequest) information(target, 'unavailable');
    }
  }

  function showRoute() {
    detailRequest++;
    const current = route();
    if (current.action) {
      setPage('detail');
      void showDetail(current.action, current.id);
    } else if (current.section === 'home') {
      setPage('home');
    } else {
      const name = current.section;
      setPage('catalogue');
      get('catalogue-heading').textContent = message(name);
      get('native-directory').onclick = () => native(name);
      if (listState(name).page) renderList(name);
      else void loadList(name);
    }
  }

  document.querySelector('.skip').addEventListener('click', (event) => {
    event.preventDefault();
    get('main').focus();
  });
  for (const button of document.querySelectorAll('[data-native]')) {
    button.addEventListener('click', () => native(button.dataset.native));
  }
  window.addEventListener('hashchange', () => {
    setNotice();
    showRoute();
    if (route().section !== 'home') get('main').focus({ preventScroll: true });
    window.scrollTo(0, 0);
  });
  get('more').addEventListener('click', () => void loadList('posts'));
  get('jump-projects').addEventListener('click', () => {
    get('projects-panel').scrollIntoView({ block: 'start' });
    get('projects-heading').focus({ preventScroll: true });
  });
  get('refresh').addEventListener('click', () => {
    if (sections) {
      void loadList('posts', true);
      void loadList('projects', true);
    } else void initialize();
  });

  async function initialize() {
    if (window.parent === window) {
      information(get('feed'), 'missingHost');
      get('refresh').disabled = true;
      return;
    }
    get('refresh').disabled = true;
    information(get('feed'), 'loading');
    try {
      const data = await request('sections');
      sections = Object.fromEntries(Object.keys(limits).map((name) => [name, data?.[name] === true]));
      locale = data?.locale === 'en' ? 'en' : 'zh-CN';
      if (data?.theme === 'light' || data?.theme === 'dark') document.documentElement.dataset.theme = data.theme;
      localize();
      setHomeSections();
      showRoute();
      void loadList('posts');
      void loadList('projects');
    } catch {
      information(get('feed'), 'unavailable');
      get('refresh').disabled = false;
    }
  }

  void initialize();
})();
