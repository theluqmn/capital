// js for tasks.html
document.addEventListener("DOMContentLoaded", () => {
    const buttonRunAll = document.getElementById("tasks-run-all");
    const buttonStopAll = document.getElementById("tasks-stop-all");
    const buttonCreate = document.getElementById("tasks-create");
    const tbody = document.getElementById("tasks-tbody");

    // top bar actions
    buttonRunAll?.addEventListener("click", () => {
        runAllTasksAction("run");
    });

    buttonStopAll?.addEventListener("click", () => {
        runAllTasksAction("stop");
    });

    buttonCreate?.addEventListener("click", () => {
        window.location.href = "/tasks/create";
    });

    // fetch all tasks from API
    async function fetchTasks() {
        const response = await fetch("/api/tasks");
        if (!response.ok) {
            throw new Error(`HTTP ${response.status}`);
        }
        return response.json();
    }

    // run an action on a single task (start, stop, delete)
    async function runTaskAction(id, action, method = "POST") {
        const response = await fetch(`/api/tasks/${encodeURIComponent(id)}/${action}`, {
            method,
        });

        if (!response.ok) {
            const errorBody = await response.json().catch(() => ({}));
            console.error(`Failed to ${action} task "${id}":`, errorBody.error || response.statusText);
        }
    }

    // run or stop all tasks
    async function runAllTasksAction(action) {
        try {
            const tasks = await fetchTasks();
            const targets = tasks.filter((task) => {
                const status = task.status ?? task.Status;
                return action === "run" ? status !== 1 : status === 1;
            });

            await Promise.all(targets.map((task) => runTaskAction(task.id ?? task.Id, action)));
            await loadTasks();
        } catch (err) {
            console.error(`Failed to ${action} all tasks:`, err);
        }
    }

    // map task status values (-1 = error, 0 = not running, 1 = running) to display
    function getStatusMeta(status) {
        if (status === 1 || status === "running" || status === "Running") {
            return { label: "Running", className: "text-[rgb(49,201,80)]", isRunning: true };
        }
        if (status === -1 || status === "error" || status === "Error") {
            return { label: "Error", className: "text-[rgb(239,68,68)]", isRunning: false };
        }
        return { label: "Not Running", className: "text-[rgb(130,130,130)]", isRunning: false };
    }

    function createActionLink(label, className, onClick) {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.textContent = label;
        btn.className = `cursor-pointer hover:underline whitespace-nowrap ${className}`;
        btn.addEventListener("click", onClick);
        return btn;
    }

    function createDivider() {
        const sep = document.createElement("span");
        sep.textContent = "|";
        sep.className = "text-[rgb(70,70,70)] select-none";
        return sep;
    }

    // render rows
    function renderRows(tasks) {
        if (!tbody) return;
        tbody.innerHTML = "";

        if (!Array.isArray(tasks) || tasks.length === 0) {
            const emptyRow = document.createElement("tr");
            const cell = document.createElement("td");
            cell.colSpan = 5;
            cell.className = "py-3 px-3 text-[rgb(100,100,100)] whitespace-nowrap";
            cell.textContent = "No tasks found";
            emptyRow.appendChild(cell);
            tbody.appendChild(emptyRow);
            return;
        }

        for (const task of tasks) {
            const taskId = task.id ?? task.Id ?? "";
            const taskName = task.name ?? task.Name ?? "";
            const directory = task.directory ?? task.Directory ?? "";
            const statusMeta = getStatusMeta(task.status ?? task.Status);

            const tr = document.createElement("tr");
            tr.className = "hover:bg-[rgb(26,26,26)] transition-colors";

            const idTd = document.createElement("td");
            idTd.className = "py-2.5 px-3 text-left text-white whitespace-nowrap text-medium";
            idTd.textContent = taskId;

            const nameTd = document.createElement("td");
            nameTd.className = "py-2.5 px-3 text-left text-[rgb(220,220,220)] text-medium whitespace-nowrap";
            nameTd.textContent = taskName;

            const dirTd = document.createElement("td");
            dirTd.className = "py-2.5 px-3 text-left text-[rgb(220,220,220)] text-medium whitespace-nowrap";
            dirTd.textContent = directory;

            const statusTd = document.createElement("td");
            statusTd.className = `py-2.5 px-3 text-left text-medium whitespace-nowrap ${statusMeta.className}`;
            statusTd.textContent = statusMeta.label;

            const actionsTd = document.createElement("td");
            actionsTd.className = "py-2.5 px-3 text-right text-medium whitespace-nowrap";

            const actionsWrap = document.createElement("div");
            actionsWrap.className = "inline-flex flex-row items-center justify-end gap-2.5 whitespace-nowrap";

            const toggleAction = statusMeta.isRunning
                ? createActionLink("Stop", "text-[rgb(239,68,68)]", async () => {
                    await runTaskAction(taskId, "stop");
                    await loadTasks();
                })
                : createActionLink("Run", "text-[rgb(49,201,80)]", async () => {
                    await runTaskAction(taskId, "run");
                    await loadTasks();
                });

            const logsAction = createActionLink("Logs", "text-[rgb(96,165,250)]", () => {
                window.location.href = `/tasks/${encodeURIComponent(taskId)}/logs`;
            });

            const editAction = createActionLink("Edit", "text-[rgb(210,210,210)]", () => {
                window.location.href = `/tasks/${encodeURIComponent(taskId)}/edit`;
            });

            const deleteAction = createActionLink("Delete", "text-[rgb(210,210,210)]", async () => {
                await runTaskAction(taskId, "delete", "DELETE");
                await loadTasks();
            });

            actionsWrap.append(
                toggleAction,
                createDivider(),
                logsAction,
                createDivider(),
                editAction,
                createDivider(),
                deleteAction
            );

            actionsTd.appendChild(actionsWrap);
            tr.append(idTd, nameTd, dirTd, statusTd, actionsTd);
            tbody.appendChild(tr);
        }
    }

    // load and display tasks
    async function loadTasks() {
        try {
            const tasks = await fetchTasks();
            renderRows(tasks);
        } catch (err) {
            console.error("Failed to fetch tasks:", err);
            if (!tbody) return;
            tbody.innerHTML = "";
            const errRow = document.createElement("tr");
            const errCell = document.createElement("td");
            errCell.colSpan = 5;
            errCell.className = "py-3 px-5 text-[rgb(255,90,90)] text-medium whitespace-nowrap";
            errCell.textContent = "Failed to load tasks";
            errRow.appendChild(errCell);
            tbody.appendChild(errRow);
        }
    }

    loadTasks();
});
