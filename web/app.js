const API_BASE = (location.protocol === 'file:') ? 'http://localhost:3600' : '';

// --- DOM Elements ---
const fetchBtn = document.getElementById('fetchBtn');
const userInput = document.getElementById('userInput');
const statusEl = document.getElementById('status');

const recentTbody = document.querySelector('#recentEventsTable tbody');
const userTbody = document.querySelector('#eventsTable tbody');

const totalEventsEl = document.getElementById('totalEvents');
const avgResponseEl = document.getElementById('avgResponse');
const uniqueUsersEl = document.getElementById('uniqueUsers');

let pageChart, typeChart;

// --- Fetch functions ---
fetchBtn.addEventListener('click', fetchUserEvents);

async function fetchUserEvents() {
    const userId = userInput.value.trim();
    userTbody.innerHTML = '';
    statusEl.textContent = '';
    if (!userId) { statusEl.textContent = 'Please enter a user id.'; return; }

    try {
        statusEl.textContent = 'Fetching...';
        const res = await fetch(`${API_BASE}/events/user/${encodeURIComponent(userId)}`);
        if (!res.ok) throw new Error(await res.text());
        const data = await res.json();
        if (!Array.isArray(data) || data.length === 0) { statusEl.textContent='No events found'; return; }

        for (const ev of data) {
            const createdAt = new Date(ev.created_at || ev.createdAt).toLocaleString();
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td>${ev.event_id ?? ev.eventID ?? '-'}</td>
                <td>${ev.event_type ?? ev.eventType ?? '-'}</td>
                <td>${ev.page ?? '-'}</td>
                <td>${ev.response_time ?? ev.responseTime ?? '-'}</td>
                <td>${createdAt}</td>
            `;
            userTbody.appendChild(tr);
        }
        statusEl.textContent = `Loaded ${data.length} events.`;
    } catch (err) {
        console.error(err);
        statusEl.textContent = 'Error fetching user events';
    }
}

async function fetchRecentEvents() {
    try {
        const res = await fetch(`${API_BASE}/events/recent`);
        const data = await res.json();
        recentTbody.innerHTML = '';
        const userSet = new Set();
        let totalResp=0;

        for (const ev of data) {
            userSet.add(ev.userID ?? ev.user_id);
            totalResp += Number(ev.responseTime ?? ev.response_time ?? 0);
            const createdAt = new Date(ev.createdAt || ev.created_at).toLocaleString();
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td>${ev.eventID ?? ev.event_id ?? '-'}</td>
                <td>${ev.userID ?? ev.user_id ?? '-'}</td>
                <td>${ev.eventType ?? ev.event_type ?? '-'}</td>
                <td>${ev.page ?? '-'}</td>
                <td>${ev.responseTime ?? ev.response_time ?? '-'}</td>
                <td>${createdAt}</td>
            `;
            recentTbody.appendChild(tr);
        }

        totalEventsEl.textContent = data.length;
        avgResponseEl.textContent = (totalResp/data.length).toFixed(2);
        uniqueUsersEl.textContent = userSet.size;

    } catch (err) {
        console.error("Error fetching recent events:", err);
    }
}

async function fetchStats() {
    try {
        const [pageRes, typeRes] = await Promise.all([
            fetch(`${API_BASE}/stats/page`),
            fetch(`${API_BASE}/stats/event-type`)
        ]);

        const pageData = await pageRes.json();
        const typeData = await typeRes.json();

        updateChart(pageChart, pageData, 'page', 'count');
        updateChart(typeChart, typeData, 'type', 'count');

    } catch(err) { console.error("Error fetching stats:", err); }
}

function updateChart(chart, data, labelKey, valueKey){
    if(!chart) return;
    chart.data.labels = data.map(d=>d[labelKey]);
    chart.data.datasets[0].data = data.map(d=>d[valueKey]);
    chart.update();
}

// --- Initialize charts ---
function initCharts(){
    const ctxPage = document.getElementById('pageChart').getContext('2d');
    pageChart = new Chart(ctxPage, {
        type:'bar',
        data: { labels:[], datasets:[{label:'Events', data:[], backgroundColor:'rgba(37,99,235,0.7)'}] },
        options: { responsive:true, plugins:{legend:{display:false}} }
    });

    const ctxType = document.getElementById('typeChart').getContext('2d');
    typeChart = new Chart(ctxType, {
        type:'bar',
        data: { labels:[], datasets:[{label:'Events', data:[], backgroundColor:'rgba(16,185,129,0.7)'}] },
        options: { responsive:true, plugins:{legend:{display:false}} }
    });
}

// --- Run on load ---
initCharts();
fetchRecentEvents();
fetchStats();
setInterval(fetchRecentEvents,5000);
setInterval(fetchStats,10000);
