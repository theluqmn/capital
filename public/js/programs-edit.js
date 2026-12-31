// javascript for submitting program edits
document.addEventListener("DOMContentLoaded", () => {
    const form = document.getElementById("program-edit-form");
    const programId = form?.dataset.id ?? "";
    if (!form || !programId) return;

    form.addEventListener("submit", async (e) => {
        e.preventDefault();

        const payload = {
            name: document.getElementById("program-name")?.value.trim() ?? "",
            directory: document.getElementById("program-directory")?.value.trim() ?? "",
            task: document.getElementById("program-task")?.value ?? "",
            command: document.getElementById("program-command")?.value.trim() ?? "",
            startup: document.getElementById("program-startup")?.checked ? 1 : 0,
        };

        try {
            const res = await fetch(`/capital/api/programs/${encodeURIComponent(programId)}`, {
                method: "PATCH",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify(payload),
            });

            if (!res.ok) {
                const errBody = await res.json().catch(() => ({}));
                console.error("Failed to update program:", errBody.error || res.statusText);
                return;
            }

            window.location.href = "/capital/programs";
        } catch (err) {
            console.error("Error updating program:", err);
        }
    });
});
