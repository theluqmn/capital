// javascript for submitting task edits
document.addEventListener("DOMContentLoaded", () => {
    const form = document.getElementById("task-edit-form");
    const taskId = form?.dataset.id ?? "";
    if (!form || !taskId) return;

    form.addEventListener("submit", async (e) => {
        e.preventDefault();

        const payload = {
            name: document.getElementById("task-name")?.value ?? "",
            directory: document.getElementById("task-directory")?.value ?? "",
            startup: document.getElementById("task-startup")?.checked ? 1 : 0,
            commands: document.getElementById("task-commands")?.value ?? "",
        };

        try {
            const res = await fetch(`/capital/api/tasks/${encodeURIComponent(taskId)}`, {
                method: "PATCH",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify(payload),
            });

            if (!res.ok) {
                const errBody = await res.json().catch(() => ({}));
                console.error("Failed to update task:", errBody.error || res.statusText);
                return;
            }

            window.location.href = "/capital/tasks";
        } catch (err) {
            console.error("Error updating task:", err);
        }
    });
});
