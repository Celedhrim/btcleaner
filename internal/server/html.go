package server

import (
	"html"
	"strings"
)

// generateHTML generates the embedded HTML for the web interface
func (s *Server) generateHTML(webRoot string) string {
	version := s.version
	if version == "" {
		version = "dev"
	}
	page := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <meta name="color-scheme" content="light dark">
    <title>BTCleaner - Dashboard</title>
    <style>
        :root {
            --bg: #f4f6f9;
            --surface: #ffffff;
            --surface-2: #f8f9fb;
            --border: #e3e7ee;
            --text: #1f2933;
            --muted: #6b7785;
            --header: #1e293b;
            --primary: #3b82f6;
            --primary-hover: #2563eb;
            --danger: #ef4444;
            --danger-hover: #dc2626;
            --success: #16a34a;
            --warn: #d97706;
            --candidate: #fff7e0;
            --candidate-hover: #ffefc2;
            --shadow: 0 1px 3px rgba(16, 24, 40, 0.08), 0 1px 2px rgba(16, 24, 40, 0.04);
            --radius: 10px;
        }

        @media (prefers-color-scheme: dark) {
            :root {
                --bg: #0f141a;
                --surface: #18202a;
                --surface-2: #1f2935;
                --border: #2a3542;
                --text: #e5e9f0;
                --muted: #94a3b8;
                --header: #111827;
                --candidate: #3a2f12;
                --candidate-hover: #4a3c16;
                --shadow: 0 1px 3px rgba(0, 0, 0, 0.4);
            }
        }

        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        [hidden] {
            display: none !important;
        }

        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            background: var(--bg);
            color: var(--text);
            line-height: 1.5;
        }

        .container {
            max-width: 1400px;
            margin: 0 auto;
            padding: 20px;
        }

        header {
            background: var(--header);
            color: #fff;
            padding: 16px 0;
            margin-bottom: 24px;
            box-shadow: var(--shadow);
        }

        header .container {
            padding-top: 0;
            padding-bottom: 0;
        }

        header .header-content {
            display: flex;
            justify-content: space-between;
            align-items: center;
            gap: 12px;
        }

        header h1 {
            font-size: 24px;
            font-weight: 600;
        }

        header p {
            opacity: 0.75;
            font-size: 14px;
        }

        header .version {
            font-size: 12px;
            opacity: 0.7;
            padding: 2px 8px;
            border: 1px solid rgba(255, 255, 255, 0.3);
            border-radius: 999px;
        }

        .stats-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
            grid-auto-flow: dense;
            gap: 16px;
            margin-bottom: 24px;
        }

        .stat-card, .card {
            background: var(--surface);
            border: 1px solid var(--border);
            border-radius: var(--radius);
            box-shadow: var(--shadow);
        }

        .stat-card {
            padding: 18px 20px;
        }

        .stat-card.wide {
            grid-column: span 2;
        }

        .stat-card h3 {
            font-size: 12px;
            color: var(--muted);
            text-transform: uppercase;
            letter-spacing: 0.04em;
            margin-bottom: 8px;
            font-weight: 600;
        }

        .stat-card .value {
            font-size: 28px;
            font-weight: 700;
            word-wrap: break-word;
        }

        .stat-card .sub {
            font-size: 13px;
            color: var(--muted);
            margin-top: 4px;
        }

        .stat-card#status-card .value {
            font-size: 18px;
        }

        .stat-card.warning .value {
            color: var(--danger);
        }

        .stat-card.success .value {
            color: var(--success);
        }

        .gauge {
            position: relative;
            height: 8px;
            margin-top: 12px;
            background: var(--surface-2);
            border: 1px solid var(--border);
            border-radius: 999px;
            overflow: hidden;
        }

        .gauge-fill {
            height: 100%;
            width: 0;
            border-radius: 999px;
            transition: width 0.4s ease, background 0.4s ease;
        }

        .gauge-fill.ok { background: var(--success); }
        .gauge-fill.warn { background: var(--warn); }
        .gauge-fill.danger { background: var(--danger); }

        .gauge-marker {
            position: absolute;
            top: 0;
            bottom: 0;
            left: 50%;
            width: 2px;
            background: var(--text);
            opacity: 0.5;
        }

        .card {
            margin-bottom: 20px;
            overflow: hidden;
        }

        .card-header {
            padding: 14px 20px;
            border-bottom: 1px solid var(--border);
            display: flex;
            flex-wrap: wrap;
            gap: 10px;
            justify-content: space-between;
            align-items: center;
            background: var(--surface-2);
        }

        .card-header h2 {
            font-size: 17px;
            font-weight: 600;
        }

        .card-header .actions {
            display: flex;
            flex-wrap: wrap;
            align-items: center;
            gap: 8px;
        }

        .card-body {
            padding: 16px 20px;
        }

        .toolbar {
            display: flex;
            flex-wrap: wrap;
            gap: 8px;
            margin-bottom: 12px;
        }

        .toolbar input, .toolbar select {
            padding: 7px 10px;
            border: 1px solid var(--border);
            border-radius: 6px;
            background: var(--surface);
            color: var(--text);
            font-size: 14px;
        }

        .toolbar input[type="search"] {
            flex: 1;
            min-width: 180px;
        }

        .table-container {
            overflow-x: auto;
        }

        table {
            width: 100%;
            border-collapse: collapse;
        }

        th {
            padding: 10px 12px;
            text-align: left;
            font-weight: 600;
            color: var(--muted);
            font-size: 13px;
            border-bottom: 2px solid var(--border);
            white-space: nowrap;
        }

        th.sortable {
            cursor: pointer;
            user-select: none;
        }

        th.sortable:hover {
            color: var(--text);
        }

        th .sort-ind {
            display: inline-block;
            width: 1em;
            margin-left: 4px;
        }

        td {
            padding: 10px 12px;
            border-bottom: 1px solid var(--border);
            font-size: 14px;
        }

        td.num {
            white-space: nowrap;
            font-variant-numeric: tabular-nums;
        }

        tbody tr:hover {
            background: var(--surface-2);
        }

        tbody tr.candidate {
            background: var(--candidate);
            box-shadow: inset 4px 0 0 var(--warn);
        }

        tbody tr.candidate:hover {
            background: var(--candidate-hover);
        }

        .btn {
            padding: 7px 14px;
            border: none;
            border-radius: 6px;
            cursor: pointer;
            font-size: 13px;
            font-weight: 500;
            transition: background 0.2s, opacity 0.2s;
        }

        .btn:disabled {
            opacity: 0.5;
            cursor: not-allowed;
        }

        .btn-danger {
            background: var(--danger);
            color: #fff;
        }

        .btn-danger:hover:not(:disabled) {
            background: var(--danger-hover);
        }

        .btn-refresh {
            background: var(--primary);
            color: #fff;
        }

        .btn-refresh:hover:not(:disabled) {
            background: var(--primary-hover);
        }

        .badge {
            display: inline-block;
            padding: 3px 8px;
            border-radius: 999px;
            font-size: 12px;
            font-weight: 600;
            white-space: nowrap;
        }

        .badge-private {
            background: rgba(22, 163, 74, 0.15);
            color: var(--success);
        }

        .badge-public {
            background: rgba(59, 130, 246, 0.15);
            color: var(--primary);
        }

        .list {
            max-height: 220px;
            overflow-y: auto;
        }

        .list-item {
            display: flex;
            justify-content: space-between;
            align-items: center;
            gap: 10px;
            padding: 7px 12px;
            background: var(--surface-2);
            border-radius: 6px;
            margin-bottom: 6px;
            font-size: 13px;
        }

        .list-item .item-name {
            font-weight: 600;
            flex: 1;
            min-width: 0;
            overflow: hidden;
            text-overflow: ellipsis;
            white-space: nowrap;
        }

        .list-item .item-info {
            display: flex;
            align-items: center;
            gap: 8px;
            color: var(--muted);
            font-size: 12px;
            white-space: nowrap;
        }

        .history-badge {
            padding: 2px 6px;
            border-radius: 4px;
            font-size: 11px;
            font-weight: 700;
        }

        .history-badge.auto {
            background: rgba(59, 130, 246, 0.15);
            color: var(--primary);
        }

        .history-badge.manual {
            background: rgba(217, 119, 6, 0.15);
            color: var(--warn);
        }

        .logs-container {
            background: #0d1117;
            color: #d4d4d4;
            padding: 12px 15px;
            border-radius: 6px;
            font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, 'Courier New', monospace;
            font-size: 12.5px;
            height: 400px;
            overflow-y: auto;
        }

        .log-entry {
            line-height: 1.6;
            white-space: pre-wrap;
            word-break: break-word;
        }

        .log-time {
            color: #6e7681;
        }

        .log-level {
            font-weight: 600;
            margin: 0 8px;
        }

        .log-level.debug { color: #9cdcfe; }
        .log-level.info { color: #4ec9b0; }
        .log-level.warn, .log-level.warning { color: #dcdcaa; }
        .log-level.error, .log-level.fatal { color: #f48771; }

        .empty {
            text-align: center;
            padding: 30px;
            color: var(--muted);
        }

        .muted {
            color: var(--muted);
            font-size: 12px;
        }

        #toasts {
            position: fixed;
            right: 20px;
            bottom: 20px;
            display: flex;
            flex-direction: column;
            gap: 8px;
            z-index: 1000;
        }

        .toast {
            min-width: 240px;
            max-width: 420px;
            padding: 10px 14px;
            border-radius: 8px;
            color: #fff;
            font-size: 14px;
            box-shadow: 0 4px 12px rgba(0, 0, 0, 0.25);
            transition: opacity 0.3s, transform 0.3s;
        }

        .toast.success { background: var(--success); }
        .toast.error { background: var(--danger); }
        .toast.info { background: var(--primary); }

        .toast.hide {
            opacity: 0;
            transform: translateY(8px);
        }

        @media (max-width: 768px) {
            .stats-grid {
                grid-template-columns: 1fr;
            }

            .stat-card.wide {
                grid-column: auto;
            }

            .container {
                padding: 10px;
            }

            th, td {
                padding: 8px;
                font-size: 12px;
            }
        }
    </style>
</head>
<body>
    <header>
        <div class="container">
            <div class="header-content">
                <div>
                    <h1>🧹 BTCleaner Dashboard</h1>
                    <p>Automatic Transmission Seedbox Cleanup</p>
                </div>
                <div class="version">` + html.EscapeString(version) + `</div>
            </div>
        </div>
    </header>

    <div class="container">
        <div class="stats-grid">
            <div class="stat-card" id="free-space-card">
                <h3>Free Space</h3>
                <div class="value" id="free-space">--</div>
                <div class="gauge" id="space-gauge" hidden title="Free space relative to the required minimum (marker)">
                    <div class="gauge-fill" id="space-gauge-fill"></div>
                    <div class="gauge-marker"></div>
                </div>
            </div>
            <div class="stat-card">
                <h3>Min Required</h3>
                <div class="value" id="min-space">--</div>
            </div>
            <div class="stat-card">
                <h3>Total Torrents</h3>
                <div class="value" id="total-torrents">--</div>
                <div class="sub" id="total-space">--</div>
            </div>
            <div class="stat-card" id="status-card">
                <h3>Status</h3>
                <div class="value" id="status">--</div>
            </div>
            <div class="stat-card wide">
                <h3>Trackers</h3>
                <div class="list" id="tracker-list">
                    <div class="empty">Loading...</div>
                </div>
            </div>
            <div class="stat-card wide">
                <h3>Cleanup History</h3>
                <div class="list" id="history-list">
                    <div class="empty">No recent deletions</div>
                </div>
            </div>
        </div>

        <div class="card">
            <div class="card-header">
                <h2>Torrents <span class="muted" id="torrents-count"></span></h2>
                <div class="actions">
                    <span class="muted" id="torrents-update">Never</span>
                    <button class="btn btn-refresh" id="torrents-refresh">Refresh</button>
                </div>
            </div>
            <div class="card-body">
                <div class="toolbar">
                    <input type="search" id="torrent-filter" placeholder="Filter by name..." aria-label="Filter by name">
                    <select id="tracker-filter" aria-label="Filter by tracker">
                        <option value="">All trackers</option>
                    </select>
                </div>
                <div class="table-container">
                    <table id="torrents-table">
                        <thead>
                            <tr>
                                <th class="sortable" data-sort="name">Name<span class="sort-ind"></span></th>
                                <th class="sortable" data-sort="tracker">Tracker<span class="sort-ind"></span></th>
                                <th class="sortable" data-sort="size">Size<span class="sort-ind"></span></th>
                                <th class="sortable" data-sort="added">Added<span class="sort-ind"></span></th>
                                <th>Action</th>
                            </tr>
                        </thead>
                        <tbody id="torrents-body">
                            <tr><td colspan="5" class="empty">Loading...</td></tr>
                        </tbody>
                    </table>
                </div>
            </div>
        </div>

        <div class="card">
            <div class="card-header">
                <h2>Logs</h2>
                <div class="actions">
                    <span class="muted" id="logs-status">Connecting...</span>
                    <button class="btn btn-refresh" id="logs-refresh">Refresh</button>
                </div>
            </div>
            <div class="card-body">
                <div class="logs-container" id="logs-container">
                    <div class="log-entry">Connecting to log stream...</div>
                </div>
            </div>
        </div>
    </div>

    <div id="toasts" aria-live="polite"></div>

    <script>
        const webRoot = '{{WEBROOT}}';
        const apiBase = webRoot === '/' ? '' : webRoot;
        const GB = 1024 * 1024 * 1024;
        const MAX_LOG_ENTRIES = 500;
        const RECONNECT_DELAY_MS = 5000;

        let torrents = [];
        let candidateIds = new Set();
        let sortKey = 'added';
        let sortDir = 1;
        let ws = null;
        let reconnectTimer = null;
        let resetLogsOnNextMessage = true;

        const sorters = {
            name: t => (t.name || '').toLowerCase(),
            tracker: t => (t.normalizedTracker || '').toLowerCase(),
            size: t => t.totalSize,
            added: t => new Date(t.addedDate).getTime()
        };

        const $ = id => document.getElementById(id);

        function escapeHtml(value) {
            return String(value == null ? '' : value).replace(/[&<>"']/g, c => ({
                '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
            })[c]);
        }

        function truncate(str, len) {
            str = String(str == null ? '' : str);
            return str.length > len ? str.substring(0, len) + '…' : str;
        }

        function formatGB(gb) {
            return Number(gb || 0).toFixed(2) + ' GB';
        }

        function getTimeAgo(date) {
            const seconds = Math.max(0, Math.floor((Date.now() - date) / 1000));
            if (seconds < 60) return seconds + 's ago';
            const minutes = Math.floor(seconds / 60);
            if (minutes < 60) return minutes + 'm ago';
            const hours = Math.floor(minutes / 60);
            if (hours < 24) return hours + 'h ago';
            return Math.floor(hours / 24) + 'd ago';
        }

        async function fetchJSON(path, options) {
            const response = await fetch(apiBase + path, options);
            if (!response.ok) {
                throw new Error(response.status + ' ' + response.statusText);
            }
            return response.json();
        }

        function toast(message, type) {
            const el = document.createElement('div');
            el.className = 'toast ' + (type || 'info');
            el.textContent = message;
            $('toasts').appendChild(el);
            setTimeout(() => {
                el.classList.add('hide');
                setTimeout(() => el.remove(), 300);
            }, 4000);
        }

        // ---- Stats ----

        function renderGauge(freeGB, minGB) {
            const gauge = $('space-gauge');
            if (!(minGB > 0)) {
                gauge.hidden = true;
                return;
            }
            gauge.hidden = false;
            // Scale: the marker (50%) is the required minimum, full bar is twice the minimum
            const pct = Math.min(freeGB / (2 * minGB), 1) * 100;
            const fill = $('space-gauge-fill');
            fill.style.width = pct + '%';
            fill.className = 'gauge-fill ' + (freeGB < minGB ? 'danger' : freeGB < minGB * 1.2 ? 'warn' : 'ok');
        }

        function renderTrackerStats(stats) {
            const list = $('tracker-list');
            if (!stats || stats.length === 0) {
                list.innerHTML = "<div class='empty'>No trackers</div>";
                return;
            }
            list.innerHTML = stats
                .slice()
                .sort((a, b) => b.size_gb - a.size_gb)
                .map(t =>
                    "<div class='list-item'>" +
                        "<span class='item-name' title='" + escapeHtml(t.name) + "'>" + escapeHtml(t.name) + "</span>" +
                        "<span class='item-info'>" + Number(t.count) + " torrents · " + formatGB(t.size_gb) + "</span>" +
                    "</div>"
                ).join('');
        }

        async function loadStats() {
            try {
                const data = await fetchJSON('/api/stats');

                $('free-space').textContent = formatGB(data.free_space_gb);
                $('min-space').textContent = formatGB(data.min_free_space_gb);
                $('total-torrents').textContent = data.total_torrents;
                $('total-space').textContent = formatGB(data.total_space_gb) + ' used';
                renderGauge(data.free_space_gb, data.min_free_space_gb);
                renderTrackerStats(data.tracker_stats);

                const freeCard = $('free-space-card');
                freeCard.classList.toggle('warning', !!data.needs_cleanup);
                freeCard.classList.toggle('success', !data.needs_cleanup);

                if (data.needs_cleanup) {
                    let statusText = '⚠️ Cleanup Needed';
                    if (data.candidates_count > 0) {
                        statusText += ' (' + data.candidates_count + ' torrents, +' + formatGB(data.space_to_recover_gb) + ')';
                    }
                    $('status').textContent = statusText;
                } else {
                    $('status').textContent = '✓ OK';
                }

                const ids = new Set(data.candidate_ids || []);
                const changed = ids.size !== candidateIds.size || Array.from(ids).some(id => !candidateIds.has(id));
                if (changed) {
                    candidateIds = ids;
                    renderTorrents();
                }
            } catch (error) {
                console.error('Failed to load stats:', error);
                $('status').textContent = '⚠️ Unable to load stats';
            }
        }

        // ---- History ----

        async function loadHistory() {
            try {
                const history = await fetchJSON('/api/history');
                const list = $('history-list');
                if (!history || history.length === 0) {
                    list.innerHTML = "<div class='empty'>No recent deletions</div>";
                    return;
                }
                list.innerHTML = history.slice(0, 20).map(h => {
                    const reasonBadge = h.reason === 'auto'
                        ? "<span class='history-badge auto'>AUTO</span>"
                        : "<span class='history-badge manual'>MANUAL</span>";
                    return "<div class='list-item'>" +
                        "<span class='item-name' title='" + escapeHtml(h.name) + "'>" + escapeHtml(h.name) + "</span>" +
                        "<span class='item-info'>" +
                            reasonBadge +
                            "<span>" + formatGB(h.size_gb) + "</span>" +
                            "<span>" + getTimeAgo(new Date(h.deleted_at)) + "</span>" +
                        "</span>" +
                    "</div>";
                }).join('');
            } catch (error) {
                console.error('Failed to load history:', error);
            }
        }

        // ---- Torrents ----

        function updateTrackerFilter() {
            const select = $('tracker-filter');
            const current = select.value;
            const names = Array.from(new Set(torrents.map(t => t.normalizedTracker))).sort();
            select.innerHTML = "<option value=''>All trackers</option>" +
                names.map(n => "<option value='" + escapeHtml(n) + "'>" + escapeHtml(n) + "</option>").join('');
            select.value = names.includes(current) ? current : '';
        }

        function updateSortIndicators() {
            document.querySelectorAll('th[data-sort]').forEach(th => {
                th.querySelector('.sort-ind').textContent =
                    th.dataset.sort === sortKey ? (sortDir === 1 ? '▲' : '▼') : '';
            });
        }

        function renderTorrents() {
            const tbody = $('torrents-body');
            const query = $('torrent-filter').value.trim().toLowerCase();
            const tracker = $('tracker-filter').value;

            const rows = torrents.filter(t =>
                (!tracker || t.normalizedTracker === tracker) &&
                (!query || (t.name || '').toLowerCase().includes(query))
            );

            const key = sorters[sortKey];
            rows.sort((a, b) => {
                const va = key(a), vb = key(b);
                return (va < vb ? -1 : va > vb ? 1 : 0) * sortDir;
            });

            updateSortIndicators();
            $('torrents-count').textContent = '(' + rows.length + ' / ' + torrents.length + ')';

            if (torrents.length === 0) {
                tbody.innerHTML = "<tr><td colspan='5' class='empty'>No torrents found</td></tr>";
                return;
            }
            if (rows.length === 0) {
                tbody.innerHTML = "<tr><td colspan='5' class='empty'>No torrents match the filter</td></tr>";
                return;
            }

            tbody.innerHTML = rows.map(t => {
                const isCandidate = candidateIds.has(t.id);
                const rowAttrs = isCandidate ? " class='candidate' title='Candidate for automatic cleanup'" : "";
                const trackerBadge = t.isPrivate
                    ? "<span class='badge badge-private' title='Private torrent'>🔒 " + escapeHtml(t.normalizedTracker) + "</span>"
                    : "<span class='badge badge-public' title='Public torrent'>🌐 " + escapeHtml(t.normalizedTracker) + "</span>";
                return "<tr" + rowAttrs + ">" +
                    "<td title='" + escapeHtml(t.name) + "'>" + escapeHtml(truncate(t.name, 70)) + "</td>" +
                    "<td>" + trackerBadge + "</td>" +
                    "<td class='num'>" + formatGB(t.totalSize / GB) + "</td>" +
                    "<td class='num'>" + escapeHtml(new Date(t.addedDate).toLocaleDateString()) + "</td>" +
                    "<td><button class='btn btn-danger' data-id='" + Number(t.id) + "'>Delete</button></td>" +
                "</tr>";
            }).join('');
        }

        async function loadTorrents() {
            try {
                torrents = (await fetchJSON('/api/torrents')) || [];
                updateTrackerFilter();
                renderTorrents();
                $('torrents-update').textContent = 'Updated: ' + new Date().toLocaleTimeString();
            } catch (error) {
                console.error('Failed to load torrents:', error);
                $('torrents-body').innerHTML = "<tr><td colspan='5' class='empty'>Failed to load torrents</td></tr>";
            }
        }

        async function deleteTorrent(id, name, button) {
            if (!confirm('Delete "' + name + '" and its data?')) {
                return;
            }
            button.disabled = true;
            try {
                await fetchJSON('/api/delete?id=' + encodeURIComponent(id), { method: 'POST' });
                toast('Deleted: ' + name, 'success');
                await loadTorrents();
                loadStats();
                loadHistory();
            } catch (error) {
                console.error('Failed to delete torrent:', error);
                toast('Failed to delete "' + name + '"', 'error');
                button.disabled = false;
            }
        }

        // ---- Logs ----

        function createLogElement(log) {
            const level = String(log.level || 'info').toLowerCase();
            const entry = document.createElement('div');
            entry.className = 'log-entry';

            const time = document.createElement('span');
            time.className = 'log-time';
            time.textContent = new Date(log.timestamp).toLocaleTimeString();

            const levelEl = document.createElement('span');
            levelEl.className = 'log-level ' + level;
            levelEl.textContent = '[' + level.toUpperCase() + ']';

            const message = document.createElement('span');
            message.textContent = log.message;

            entry.append(time, levelEl, message);
            return entry;
        }

        function appendLogs(logs, replace) {
            const container = $('logs-container');
            const wasAtBottom = container.scrollHeight - container.scrollTop - container.clientHeight < 30;

            if (replace) {
                container.replaceChildren();
            }
            const fragment = document.createDocumentFragment();
            logs.forEach(log => fragment.appendChild(createLogElement(log)));
            container.appendChild(fragment);

            while (container.childElementCount > MAX_LOG_ENTRIES) {
                container.firstElementChild.remove();
            }
            // Only auto-scroll if the user was already following the tail
            if (replace || wasAtBottom) {
                container.scrollTop = container.scrollHeight;
            }
        }

        async function loadLogs() {
            try {
                appendLogs((await fetchJSON('/api/logs')) || [], true);
            } catch (error) {
                console.error('Failed to load logs:', error);
                toast('Failed to load logs', 'error');
            }
        }

        function scheduleReconnect() {
            if (reconnectTimer) return;
            reconnectTimer = setTimeout(() => {
                reconnectTimer = null;
                connectWebSocket();
            }, RECONNECT_DELAY_MS);
        }

        function connectWebSocket() {
            if (ws && (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING)) {
                return;
            }
            const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
            const socket = new WebSocket(protocol + '//' + window.location.host + apiBase + '/ws/logs');
            ws = socket;

            socket.onopen = () => {
                $('logs-status').textContent = '🟢 Live';
                // The server replays its log buffer on connect: replace instead of duplicating
                resetLogsOnNextMessage = true;
            };

            socket.onmessage = event => {
                let log;
                try {
                    log = JSON.parse(event.data);
                } catch (e) {
                    return;
                }
                appendLogs([log], resetLogsOnNextMessage);
                resetLogsOnNextMessage = false;
            };

            socket.onclose = () => {
                if (ws === socket) {
                    ws = null;
                }
                $('logs-status').textContent = '🔴 Disconnected, retrying...';
                scheduleReconnect();
            };
        }

        // ---- Events ----

        $('torrents-body').addEventListener('click', event => {
            const button = event.target.closest('button[data-id]');
            if (!button) return;
            const id = Number(button.dataset.id);
            const torrent = torrents.find(t => t.id === id);
            deleteTorrent(id, torrent ? torrent.name : '#' + id, button);
        });

        document.querySelector('#torrents-table thead').addEventListener('click', event => {
            const th = event.target.closest('th[data-sort]');
            if (!th) return;
            if (sortKey === th.dataset.sort) {
                sortDir = -sortDir;
            } else {
                sortKey = th.dataset.sort;
                sortDir = 1;
            }
            renderTorrents();
        });

        $('torrent-filter').addEventListener('input', renderTorrents);
        $('tracker-filter').addEventListener('change', renderTorrents);
        $('torrents-refresh').addEventListener('click', loadTorrents);
        $('logs-refresh').addEventListener('click', loadLogs);

        function refreshAll() {
            loadTorrents().then(loadStats);
            loadHistory();
        }

        // Skip polling while the tab is hidden, catch up when it becomes visible again
        function every(fn, ms) {
            setInterval(() => {
                if (!document.hidden) fn();
            }, ms);
        }

        document.addEventListener('visibilitychange', () => {
            if (!document.hidden) refreshAll();
        });

        refreshAll();
        connectWebSocket();

        every(loadStats, 10000);
        every(loadTorrents, 30000);
        every(loadHistory, 30000);
    </script>
</body>
</html>`

	return strings.ReplaceAll(page, "{{WEBROOT}}", webRoot)
}
