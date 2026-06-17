/**
 * Minimal runtime Chinese translator for agentsview.
 * Injected into index.html, walks DOM after app renders.
 */
(function() {
  // Only long, unambiguous keys to avoid substring corruption
  const map = {
    // Navigation
    "Sessions": "会话",
    "Token Usage": "Token 用量",
    "Search sessions...": "搜索会话…",
    "Toggle sidebar (b)": "切换侧栏 (b)",
    "Filter block types": "筛选内容类型",
    "Block Visibility": "内容可见性",
    "User messages": "用户消息",
    "Assistant text": "助手文本",
    "Thinking blocks": "思考过程",
    "Tool calls": "工具调用",
    "Code blocks": "代码块",
    "Normal transcript — show all messages": "标准视图 — 显示所有消息",
    "Focused transcript — user prompts and final answers only": "聚焦视图 — 仅显示提示和最终回答",
    "Copy Markdown link": "复制 Markdown 链接",
    "Copy source file path": "复制源文件路径",
    "Public Gist": "公开 Gist",
    "Secret Gist": "私密 Gist",
    "All Projects": "全部项目",
    "Filter projects...": "筛选项目…",
    "No matching projects": "无匹配项目",
    "Select project": "选择项目",

    // Session
    "Copy session ID": "复制会话 ID",
    "Estimated session cost": "预估会话费用",
    "Copy link to session": "复制会话链接",
    "Hide session analysis": "隐藏会话分析",
    "Show session analysis": "显示会话分析",
    "Find in session (/)": "会话内搜索 (/)",
    "Session actions": "会话操作",
    "Resume In…": "继续于…",
    "Claude Desktop": "Claude 桌面版",

    // Status Bar
    "sync not ready": "同步未就绪",
    "remote server unreachable": "远程服务器不可达",
    "update available": "有新版本",
    "version mismatch - reload": "版本不匹配 — 重载",

    // Sidebar
    "Expand … group": "展开分组",
    "Collapse … group": "收起分组",
    "Star session": "收藏会话",
    "Unstar session": "取消收藏",

    // Dashboard
    "Refresh analytics": "刷新分析",
    "Export CSV": "导出 CSV",
    "Activity by Day and Hour": "按日/小时活跃量",
    "Top Sessions": "热门会话",
    "Filter to unclean sessions": "筛选未清理会话",
    "By Messages": "按消息数",
    "By Duration": "按时长",
    "By Output Tokens": "按输出 Token",
    "No sessions in range": "范围内无会话",
    "Session Shape": "会话形态",
    "Tool Usage": "工具使用",
    "Agent Comparison": "代理对比",
    "Top Skills": "热门技能",
    "Session Health": "会话健康度",
    "Grade Distribution": "等级分布",
    "Outcome Distribution": "结果分布",
    "Health Trend": "健康趋势",
    "No trend data": "无趋势数据",
    "No data": "无数据",
    "No sessions": "无会话",

    // Usage
    "Refresh usage data": "刷新用量",
    "Total Cost": "总费用",
    "Input Tokens": "输入 Token",
    "Output Tokens": "输出 Token",
    "Daily Burn": "日均消耗",
    "Peak Day": "峰值日",
    "Cache Hit": "缓存命中",
    "Top Sessions by Cost": "按费用排行",
    "Cache Efficiency": "缓存效率",
    "Cache Reads": "缓存读取",
    "Cache Writes": "缓存写入",
    "Uncached Input": "未缓存输入",
    "No token data": "无 Token 数据",

    // Settings
    "Loading settings...": "加载设置…",
    "Authentication Required": "需要认证",
    "Paste auth token": "粘贴令牌",
    "Disconnect and reset": "断开并重置",
    "Full Resync": "全量重同步",
    "Full resync": "全量重同步",
    "Agent Directories": "代理目录",
    "Not configured": "未配置",
    "Message layout": "消息布局",
    "Block visibility": "内容可见性",
    "Launch mode": "启动模式",
    "Auto-detect": "自动检测",
    "Clipboard only": "仅剪贴板",
    "Terminal binary": "终端程序",
    "GitHub Integration": "GitHub 集成",
    "Save token": "保存令牌",
    "Remote Access": "远程访问",
    "Remote Connection": "远程连接",
    "Connect to Remote Server": "连接远程服务器",
    "Server URL": "服务器 URL",
    "Test Connection": "测试连接",
    "Worktree mappings": "工作树映射",

    // Modals
    "Delete Session": "删除会话",
    "Move to Trash": "移入回收站",
    "Keyboard Shortcuts": "键盘快捷键",
    "Software Update": "软件更新",
    "Import Conversations": "导入对话",
    "Drop your file here": "将文件拖放到此处",
    "or click to browse": "或点击浏览",
    "Import more": "继续导入",

    // Filters
    "Filter sessions": "筛选会话",
    "Group by agent": "按代理分组",
    "Group by project": "按项目分组",
    "Starred only": "仅收藏",
    "Recently Active": "最近活跃",
    "Hide single-turn": "隐藏单轮",
    "Include automated sessions": "包含自动化",
    "Hide unknown": "隐藏未知",
    "All agents": "全部代理",
    "Clear filters": "清除筛选",

    // Pinned
    "Pinned Messages": "已钉选消息",
    "No pinned messages": "无钉选消息",
    "Loading pins...": "加载钉选…",
    "Go to message": "跳转消息",
    "Copy message": "复制消息",

    // Trash
    "Empty Trash": "清空回收站",
    "Trash is empty": "回收站为空",
    "Loading trash...": "加载回收站…",
    "Delete Forever": "永久删除",
    "Restore session": "恢复会话",
    "Permanently delete": "永久删除",

    // Trends
    "Computing trends...": "计算趋势中…",
    "Normalize by number of messages": "按消息数标准化",

    // Content
    "Find in session…": "会话内查找…",
    "Previous match (Shift+Enter)": "上一个 (Shift+Enter)",
    "Next match (Enter)": "下一个 (Enter)",
    "Close (Esc)": "关闭 (Esc)",

    // Misc
    "Resume": "继续",
    "Delete": "删除",
    "Restore": "恢复",
    "Expand": "展开",
    "Collapse": "收起",
    "Unpin": "取消钉选",
    "Unstar": "取消收藏",
    "Default": "默认",
    "Compact": "紧凑",
    "Stream": "流式",
    "Light": "浅色",
    "Dark": "深色",
    "completed": "已完成",
    "abandoned": "已放弃",
    "errored": "错误",
    "unknown": "未知",
    "Loading...": "加载中…",
    "No results": "无结果",
    "No matches": "无匹配",
    "No agents": "无代理",
    "No machines": "无机器",

    // ── Settings (additional) ──
    "Appearance": "外观",
    "Theme, layout, and block visibility preferences.": "主题、布局和内容可见性偏好。",
    "Theme": "主题",
    "Configure how sessions are resumed in your terminal.": "配置如何在终端中继续会话。",
    "Token used for publishing sessions as GitHub Gists.": "用于将会话发布为 GitHub Gist 的令牌。",
    "Connect to a remote agentsview server or enable remote access for this instance.": "连接远程服务器或为此实例启用远程访问。",
    "Map worktree path prefixes to canonical projects on this machine.": "将工作树路径前缀映射到本机的标准项目。",
    "Directories scanned for session data. Configured via environment variables or config file.": "扫描会话数据的目录。通过环境变量或配置文件配置。",
    "Save": "保存",
    "Saving...": "保存中…",
    "Cancel": "取消",
    "Authenticate": "认证",
    "Testing...": "测试中…",
    "Connect": "连接",
    "Connected to": "已连接到",
    "Disconnect": "断开",
    "Disconnected. Reloading...": "已断开，重新加载中…",
    "Connected. Reloading...": "已连接，重新加载中…",
    "Connection failed": "连接失败",
    "Configured": "已配置",
    "Not configured": "未配置",
    "Edit": "编辑",
    "Enabled": "已启用",
    "Disabled": "已禁用",
    "On": "开",
    "Off": "关",
    "Add mapping": "添加映射",
    "Save mapping": "保存映射",
    "Apply mappings": "应用映射",
    "Applying...": "应用中…",
    "Loading mappings...": "加载映射中…",
    "No worktree mappings configured.": "未配置工作树映射。",
    "Worktree mappings are available in local mode only.": "工作树映射仅在本地模式下可用。",

    // ── More / Navigation ──
    "More navigation": "更多导航",
    "Home": "首页",
    "Normal": "标准",
    "Focused": "聚焦",
    "Copy Markdown link": "复制 Markdown 链接",
    "Copy source file path": "复制源文件路径",
    "Publish": "发布",
    "Public Gist": "公开 Gist",
    "Secret Gist": "私密 Gist",
    "Import": "导入",
    "Layout": "布局",
    "Export": "导出",
    "Sync": "同步",
    "Perf": "性能",
    "Open performance debug": "打开性能调试",

    // ── Status messages ──
    "Scanning …": "扫描中…",
    "Syncing …%": "同步中…%",
    "Syncing...": "同步中…",
    "synced …": "已同步…",
    "A new version is available: …": "新版本可用：…",
    "Frontend and backend versions differ. Click to reload.": "前后端版本不一致，点击重新加载。",
    "Can't reach the remote server. Open settings to check the URL, token, or disconnect.": "无法连接远程服务器。请检查 URL、令牌或断开连接。",

    // ── In-session breadcrumb ──
    "Copied!": "已复制！",
    "Command copied!": "命令已复制！",
    "Path copied!": "路径已复制！",
    "Failed to open": "打开失败",
    "Not supported": "不支持",
    "No path available": "无可用路径",
    "Claude Desktop": "Claude 桌面版",
    "Resumed in …": "已在…继续",
    "Opened in …": "已在…打开",

    // ── Trash additional ──
    "You can restore it later from the Trash page.": "您可以稍后从回收站恢复。",
    "Deleted sessions are kept until you permanently delete them or empty the trash.": "已删除的会话将保留至永久删除或清空回收站。",
    "Deleted sessions will appear here.": "已删除的会话将在此处显示。",

    // ── Modals additional ──
    "Create token on GitHub": "在 GitHub 创建令牌",
    "Save & Publish": "保存并发布",
    "View URL": "查看 URL",
    "Gist URL": "Gist URL",
    "Open in Browser": "在浏览器中打开",
    "No session selected": "未选择会话",
    "Publish failed": "发布失败",
    "Start Full Resync": "开始全量重同步",
    "Preparing...": "准备中…",
    "Re-parse all session files from scratch. Existing sessions will be updated in place — no data is deleted.": "从头重新解析所有会话文件。现有会话将原地更新，不会删除任何数据。",
    "A sync is already in progress.": "同步已在进行中。",
    "You're running the latest version": "您正在运行最新版本",

    // ── Charts / Analytics ──
    "Refresh analytics": "刷新分析",
    "Export CSV": "导出 CSV",
    "$… saved vs uncached": "¥… 对比未缓存节省",
    "Filter to unclean sessions": "筛选未清理会话",
    "Daily average health score · bar color = grade": "日均健康评分 · 柱色 = 等级",
    "No trend data": "无趋势数据",
    "no scored sessions": "无评分会话",
    "{N} scored · {N} unscored": "{N} 已评分 · {N} 未评分",

    // ── Short keys (safe context only) ──
    "Copy": "复制",
    "Close": "关闭",
    "Open": "打开",
    "Done": "完成",
    "Name": "名称",
  };

  const TITLE = "AgentsView 汉化版";

  function translateNode(node) {
    if (node.nodeType === 3) { // Text node
      let text = node.textContent;
      let changed = false;
      for (const [en, cn] of Object.entries(map)) {
        if (text.includes(en)) {
          text = text.replaceAll(en, cn);
          changed = true;
        }
      }
      if (changed) node.textContent = text;
    } else if (node.nodeType === 1 && node.nodeName !== 'SCRIPT' && node.nodeName !== 'STYLE') {
      // Translate placeholder attributes
      if (node.placeholder) {
        for (const [en, cn] of Object.entries(map)) {
          if (node.placeholder === en) { node.placeholder = cn; break; }
        }
      }
      // Translate title attributes
      if (node.title) {
        for (const [en, cn] of Object.entries(map)) {
          if (node.title === en) { node.title = cn; break; }
        }
      }
      // Translate aria-label
      if (node.getAttribute && node.getAttribute('aria-label')) {
        const label = node.getAttribute('aria-label');
        for (const [en, cn] of Object.entries(map)) {
          if (label === en) { node.setAttribute('aria-label', cn); break; }
        }
      }
      // Recurse
      for (const child of node.childNodes) translateNode(child);
    }
  }

  // Set title
  document.title = TITLE;

  // Translate after initial render, and watch for changes
  function translate() { translateNode(document.body); }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', () => setTimeout(translate, 500));
  } else {
    setTimeout(translate, 500);
  }

  // Watch for dynamic content
  new MutationObserver(() => translate()).observe(document.body, {
    childList: true, subtree: true, characterData: true
  });
})();
