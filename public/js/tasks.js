// javascript for /tasks
document.addEventListener("DOMContentLoaded", () => {
    const tbody = document.getElementById("tasks-tbody");
    const STATUS = {
        1: { label: "Running", cls: "text-[rgb(49,201,80)]", running: true },
        "-1": { label: "Error", cls: "text-[rgb(239,68,68)]", running: false },
        0: { label: "Not Running", cls: "text-[rgb(130,130,130)]", running: false },
    };

    const api = (url, method = "POST") => fetch(url, { method });

    // get all tasks
    const fetchTasks = async () => {
        const res = await fetch("/api/tasks");
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        return res.json();
    };

    // start/stop a task
    const runTaskAction = async (id, action) => {
        const res = await api(`/api/tasks/${encodeURIComponent(id)}/${action}`);
        if (!res.ok) console.error(`Failed to ${action} task "${id}"`);
    };

    // start/stop all tasks
    const runAllTasksAction = async (action) => {
        const tasks = await fetchTasks();
        const targets = tasks.filter((t) => {
            const s = t.status ?? t.Status;
            return action === "run" ? s !== 1 : s === 1;
        });
        await Promise.all(targets.map((t) => runTaskAction(t.id ?? t.Id, action)));
        await loadTasks();
    };

    // delete a task
    const deleteTask = async (id) => {
        if (!window.confirm(`Confirm deletion of task "${id}"?.`)) {
            return;
        }

        const res = await api(`/api/tasks/${encodeURIComponent(id)}`, "DELETE");
        if (!res.ok) console.error(`Failed to delete task "${id}"`);
        await loadTasks();
    };

    const btn = (text, cls, onClick) => {
        const el = document.createElement("button");
        el.type = "button";
        el.textContent = text;
        el.className = `cursor-pointer hover:underline whitespace-nowrap ${cls}`;
        el.onclick = onClick;
        return el;
    };

    // render the table rows
    const renderRows = (tasks) => {
        if (!tbody) return;
        tbody.innerHTML = "";

        if (!tasks?.length) {
            tbody.innerHTML = `<tr><td colspan="5" class="py-3 px-3 text-[rgb(100,100,100)]">No tasks found</td></tr>`;
            return;
        }

        for (const task of tasks) {
            const id = task.id ?? task.Id ?? "";
            const name = task.name ?? task.Name ?? "";
            const dir = task.directory ?? task.Directory ?? "";
            const st = STATUS[task.status ?? task.Status] ?? STATUS[0];

            const tr = document.createElement("tr");
            tr.className = "hover:bg-[rgb(26,26,26)] transition-colors";
            tr.innerHTML = `
                <td class="py-2.5 px-3 text-left text-white whitespace-nowrap">${id}</td>
                <td class="py-2.5 px-3 text-left text-[rgb(220,220,220)] whitespace-nowrap">${name}</td>
                <td class="py-2.5 px-3 text-left text-[rgb(220,220,220)] whitespace-nowrap">${dir}</td>
                <td class="py-2.5 px-3 text-left whitespace-nowrap ${st.cls}">${st.label}</td>
                <td class="py-2.5 px-3 text-right whitespace-nowrap"></td>
            `;

            const actions = document.createElement("div");
            actions.className = "inline-flex items-center justify-end gap-2.5 whitespace-nowrap";

            const toggle = st.running
                ? btn("Stop", "text-[rgb(239,68,68)]", async () => { await runTaskAction(id, "stop"); await loadTasks(); })
                : btn("Run", "text-[rgb(49,201,80)]", async () => { await runTaskAction(id, "run"); await loadTasks(); });

            const logs = btn("Logs", "text-[rgb(96,165,250)]", () => { location.href = `/tasks/${encodeURIComponent(id)}/logs`; });
            const edit = btn("Edit", "text-[rgb(210,210,210)]", () => { location.href = `/tasks/${encodeURIComponent(id)}/edit`; });
            const del = btn(
                "Delete",
                "transition-colors duration-300 text-[rgb(210,210,210)] hover:text-[rgb(239,68,68)]",
                () => deleteTask(id)
            );
            const sep = () => Object.assign(document.createElement("span"), { textContent: "|", className: "text-[rgb(70,70,70)] select-none" });

            actions.append(toggle, sep(), logs, sep(), edit, sep(), del);
            tr.lastElementChild.appendChild(actions);
            tbody.appendChild(tr);
        }
    };

    // load all the tasks
    const loadTasks = async () => {
        try {
            renderRows(await fetchTasks());
        } catch (err) {
            console.error("Failed to fetch tasks:", err);
            if (tbody) {
                tbody.innerHTML = `<tr><td colspan="5" class="py-3 px-5 text-[rgb(255,90,90)]">Failed to load tasks</td></tr>`;
            }
        }
    };

    // linking to html
    document.getElementById("tasks-run-all")?.addEventListener("click", () => runAllTasksAction("run"));
    document.getElementById("tasks-stop-all")?.addEventListener("click", () => runAllTasksAction("stop"));
    document.getElementById("tasks-create")?.addEventListener("click", () => { location.href = "/tasks/create"; });

    loadTasks();
});
