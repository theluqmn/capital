document.addEventListener("DOMContentLoaded", () => {
    const MAX_POINTS = 20;
    const cfg = document.getElementById("overview-config")?.dataset ?? {};
    const num = (v) => (Number.isFinite(Number(v)) ? Math.max(0, Math.min(100, Number(v))) : 0);

    const series = {
        labels: [""],
        cpu: [num(cfg.cpu)],
        mem: [num(cfg.mem)],
        disk: [num(cfg.disk)],
    };

    const colorFor = (pct) => {
        if (pct > 90) return { stroke: "rgb(239, 68, 68)", fill: "rgba(239, 68, 68, 0.16)", text: "rgb(239, 68, 68)" };
        if (pct >= 70) return { stroke: "rgb(250, 204, 21)", fill: "rgba(250, 204, 21, 0.16)", text: "rgb(250, 204, 21)" };
        return { stroke: "rgb(49, 201, 80)", fill: "rgba(49, 201, 80, 0.16)", text: "rgb(49, 201, 80)" };
    };

    const makeChart = (canvasId) => {
        const ctx = document.getElementById(canvasId)?.getContext("2d");
        if (!ctx || typeof Chart === "undefined") return null;

        return new Chart(ctx, {
            type: "line",
            data: {
                labels: [...series.labels],
                datasets: [{ data: [], borderWidth: 2, pointRadius: 0, tension: 0.2, fill: true }],
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                animation: false,
                plugins: { legend: { display: false } },
                scales: {
                    x: { display: false },
                    y: {
                        min: 0,
                        max: 100,
                        grid: { color: "rgba(115, 115, 115, 0.16)" },
                        ticks: { stepSize: 50, color: "rgb(115, 115, 115)", callback: (v) => `${v}%` },
                    },
                },
            },
        });
    };

    const charts = {
        cpu: makeChart("cpu-canvas"),
        mem: makeChart("mem-canvas"),
        disk: makeChart("disk-canvas"),
    };

    const updateMetric = (key, rawVal) => {
        const val = Number(num(rawVal).toFixed(2));
        const formatted = `${val.toFixed(2)}%`;
        const palette = colorFor(val);

        const pctEl = document.getElementById(`${key}-pct`);
        if (pctEl) {
            pctEl.textContent = formatted;
            pctEl.style.color = palette.text;
        }

        series[key].push(val);
        if (series[key].length > MAX_POINTS) series[key].shift();

        const chart = charts[key];
        if (chart) {
            const ds = chart.data.datasets[0];
            chart.data.labels = series.labels;
            ds.data = series[key];
            ds.borderColor = palette.stroke;
            ds.backgroundColor = palette.fill;
            chart.update("none");
        }
    };

    const renderAll = (snap) => {
        series.labels.push(new Date().toLocaleTimeString());
        if (series.labels.length > MAX_POINTS) series.labels.shift();

        updateMetric("cpu", snap.cpu_percent);
        updateMetric("mem", snap.mem_percent);
        updateMetric("disk", snap.disk_percent);

        const clockEl = document.getElementById("spec-clock");
        if (clockEl && typeof snap.cpu_frequency === "number" && snap.cpu_frequency > 0) {
            clockEl.textContent = `${snap.cpu_frequency} Hz`;
        }
    };

    updateMetric("cpu", series.cpu[0]);
    updateMetric("mem", series.mem[0]);
    updateMetric("disk", series.disk[0]);

    fetch("/capital/api/resources/info", { credentials: "same-origin" })
        .then((r) => (r.ok ? r.json() : null))
        .then((data) => {
            if (!data) return;
            const info0 = Array.isArray(data.cpu_info) ? data.cpu_info[0] : null;
            const modelEl = document.getElementById("spec-cpu-model");
            const archEl = document.getElementById("spec-os");
            const coresEl = document.getElementById("spec-cores");
            const hostEl = document.getElementById("spec-host");

            if (modelEl && info0?.modelName) modelEl.textContent = info0.modelName;
            if (archEl) archEl.textContent = info0?.vendorId || "N/A";
            if (coresEl && typeof data.physical_cores === "number" && typeof data.logical_cores === "number") {
                coresEl.textContent = `${data.physical_cores}P / ${data.logical_cores}L`;
            }
            if (hostEl) hostEl.textContent = location.host || "localhost";
        })
        .catch(() => {});

    const basePath = location.pathname.startsWith("/capital") ? "/capital" : "";
    
    const connect = () => {
        const proto = location.protocol === "https:" ? "wss:" : "ws:";
        const ws = new WebSocket(`${proto}//${location.host}${basePath}/api/resources/ws`);
        
        ws.onmessage = (e) => {
            console.log("WS message:", e.data);
            try {
                const payload = JSON.parse(e.data);
                if (!payload.error) {
                    renderAll(payload);
                } else {
                    console.error("WS error payload:", payload.error);
                }
            } catch (err) {
                console.error("WS parse error:", err);
            }
        };

        ws.onclose = () => setTimeout(connect, 2000);
        ws.onerror = () => ws.close();
    };
    connect();
});