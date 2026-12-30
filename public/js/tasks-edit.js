// javascript for loading up existing data for task form
document.addEventListener("DOMContentLoaded", async () => {
    const match = window.location.pathname.match(/^\/tasks\/([^/]+)\/edit\/?$/);
    const taskId = match ? decodeURIComponent(match[1]) : "";

    const form = document.getElementById("task-edit-form");
    const idInput = document.getElementById("task-id");
    const nameInput = document.getElementById("task-name");
    const dirInput = document.getElementById("task-directory");
    const startupInput = document.getElementById("task-startup");
    const commandsInput = document.getElementById("task-commands");

    if (!taskId) return;

    try {
        const res = await fetch(`/api/tasks/${encodeURIComponent(taskId)}`);
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        const task = await res.json();

        if (idInput) idInput.value = task.id ?? task.Id ?? taskId;
        if (nameInput) nameInput.value = task.name ?? task.Name ?? "";
        if (dirInput) dirInput.value = task.directory ?? task.Directory ?? "";
        if (startupInput) startupInput.checked = Number(task.startup ?? task.Startup ?? 0) === 1;
        if (commandsInput) commandsInput.value = task.commands ?? task.Commands ?? "";
    } catch (err) {
        console.error("Failed to load task:", err);
    }

    form?.addEventListener("submit", async (e) => {
        e.preventDefault();

        const payload = {
            name: nameInput?.value ?? "",
            directory: dirInput?.value ?? "",
            startup: startupInput?.checked ? 1 : 0,
            commands: commandsInput?.value ?? "",
        };

        try {
            const res = await fetch(`/api/tasks/${encodeURIComponent(taskId)}`, {
                method: "PATCH",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify(payload),
            });

            if (!res.ok) {
                const errBody = await res.json().catch(() => ({}));
                console.error("Failed to update task:", errBody.error || res.statusText);
                return;
            }

            window.location.href = "/tasks";
        } catch (err) {
            console.error("Error updating task:", err);
        }
    });
});
