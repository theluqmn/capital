// javascript for /programs
document.addEventListener("DOMContentLoaded", () => {
    const tbody = document.getElementById("programs-tbody");
    const api = (url, method = "POST") => fetch(url, { method });

    const runProgramAction = async (id, action) => {
        const res = await api(`/capital/api/programs/${encodeURIComponent(id)}/${action}`, "POST");
        if (!res.ok) {
            const errBody = await res.json().catch(() => ({}));
            console.error(`Failed to ${action} program "${id}":`, errBody.error || res.statusText);
        }
        location.reload();
    };

    const runAllProgramsAction = async (action) => {
        const rows = [...(tbody?.querySelectorAll("tr[data-status]") ?? [])];
        const targets = rows
            .map((row) => ({
                id: row.querySelector("[data-id]")?.dataset.id,
                status: Number(row.dataset.status),
            }))
            .filter((item) => item.id && (action === "start" ? item.status !== 1 : item.status === 1));

        await Promise.all(targets.map((item) => api(`/capital/api/programs/${encodeURIComponent(item.id)}/${action}`, "POST")));
        location.reload();
    };

    const deleteProgram = async (id) => {
        if (!window.confirm(`Confirm deletion of program "${id}"?`)) return;

        const res = await api(`/capital/api/programs/${encodeURIComponent(id)}`, "DELETE");
        if (!res.ok) {
            const errBody = await res.json().catch(() => ({}));
            console.error(`Failed to delete program "${id}":`, errBody.error || res.statusText);
        }
        location.reload();
    };

    tbody?.addEventListener("click", (e) => {
        const target = e.target.closest("[data-action]");
        if (!target) return;

        const { action, id } = target.dataset;
        if (!id) return;

        if (action === "start" || action === "stop") runProgramAction(id, action);
        if (action === "delete") deleteProgram(id);
    });

    document.getElementById("programs-start-all")?.addEventListener("click", () => runAllProgramsAction("start"));
    document.getElementById("programs-stop-all")?.addEventListener("click", () => runAllProgramsAction("stop"));
    document.getElementById("programs-create")?.addEventListener("click", () => {
        location.href = "/capital/programs/create";
    });
});