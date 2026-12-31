// javascript for /tasks
document.addEventListener("DOMContentLoaded", () => {
    const tbody = document.getElementById("tasks-tbody");
    const api = (url, method = "POST") => fetch(url, { method });

    const runTaskAction = async (id, action) => {
        const res = await api(`/capital/api/tasks/${encodeURIComponent(id)}/${action}`, "POST");
        if (!res.ok) console.error(`Failed to ${action} task "${id}"`);
        location.reload();
    };

    const runAllTasksAction = async (action) => {
        const rows = [...(tbody?.querySelectorAll("tr[data-status]") ?? [])];
        const targets = rows
            .map((row) => ({
                id: row.querySelector("[data-id]")?.dataset.id,
                status: Number(row.dataset.status),
            }))
            .filter((item) => item.id && (action === "run" ? item.status !== 1 : item.status === 1));

        await Promise.all(targets.map((item) => api(`/capital/api/tasks/${encodeURIComponent(item.id)}/${action}`, "POST")));
        location.reload();
    };

    const deleteTask = async (id) => {
        if (!window.confirm(`Confirm deletion of task "${id}"?`)) return;

        const res = await api(`/capital/api/tasks/${encodeURIComponent(id)}`, "DELETE");
        if (!res.ok) console.error(`Failed to delete task "${id}"`);
        location.reload();
    };

    tbody?.addEventListener("click", (e) => {
        const target = e.target.closest("[data-action]");
        if (!target) return;

        const { action, id } = target.dataset;
        if (!id) return;

        if (action === "run" || action === "stop") runTaskAction(id, action);
        if (action === "delete") deleteTask(id);
    });

    document.getElementById("tasks-start-all")?.addEventListener("click", () => runAllTasksAction("run"));
    document.getElementById("tasks-stop-all")?.addEventListener("click", () => runAllTasksAction("stop"));
    document.getElementById("tasks-create")?.addEventListener("click", () => {
        location.href = "/capital/tasks/create";
    });
});