// js for programs.html
document.addEventListener("DOMContentLoaded", () => {
    const buttonStartAll = document.getElementById("programs-start-all");
    const buttonStopAll = document.getElementById("programs-stop-all");
    const buttonCreate = document.getElementById("programs-create");
    const tbody = document.getElementById("programs-tbody");

    // top bar actions
    buttonStartAll?.addEventListener("click", () => {
        runAllProgramsAction("start");
    });

    buttonStopAll?.addEventListener("click", () => {
        runAllProgramsAction("stop");
    });

    buttonCreate?.addEventListener("click", () => {
        window.location.href = "/programs/create";
    });

    // fetch all programs from API
    async function fetchPrograms() {
        const response = await fetch("/api/programs");
        if (!response.ok) {
            throw new Error(`HTTP ${response.status}`);
        }
        return response.json();
    }

    // run an action on a single program (start, stop, delete)
    async function runProgramAction(id, action, method = "POST") {
        const response = await fetch(`/api/programs/${encodeURIComponent(id)}/${action}`, {
            method,
        });

        if (!response.ok) {
            const errorBody = await response.json().catch(() => ({}));
            console.error(`Failed to ${action} program "${id}":`, errorBody.error || response.statusText);
        }
    }

    // run start/stop on all programs
    async function runAllProgramsAction(action) {
        try {
            const programs = await fetchPrograms();
            const targets = programs.filter((program) =>
                action === "start" ? program.status !== 1 : program.status === 1
            );

            await Promise.all(targets.map((program) => runProgramAction(program.id, action)));
            await loadPrograms();
        } catch (err) {
            console.error(`Failed to ${action} all programs:`, err);
        }
    }

    // map numeric or string status values to display label + color class
    function getStatusMeta(status) {
        if (status === 1 || status === "running" || status === "Running") {
            return { label: "Running", className: "text-[rgb(49,201,80)]", isRunning: true };
        }
        if (status === 2 || status === "error" || status === "Error") {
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

    // render rows matching the target table design
    function renderRows(programs) {
        if (!tbody) return;
        tbody.innerHTML = "";
    
        if (!Array.isArray(programs) || programs.length === 0) {
            const emptyRow = document.createElement("tr");
            const cell = document.createElement("td");
            cell.colSpan = 5;
            cell.className = "py-3 px-3 text-[rgb(100,100,100)] whitespace-nowrap";
            cell.textContent = "No programs found";
            emptyRow.appendChild(cell);
            tbody.appendChild(emptyRow);
            return;
        }
    
        for (const program of programs) {
            const programId = program.id ?? program.Id ?? "";
            const programName = program.name ?? program.Name ?? "";
            const directory = program.directory ?? program.Directory ?? "";
            const statusMeta = getStatusMeta(program.status ?? program.Status);
    
            const tr = document.createElement("tr");
            tr.className = "hover:bg-[rgb(26,26,26)] transition-colors";
    
            const idTd = document.createElement("td");
            idTd.className = "py-2.5 px-3 text-left text-white whitespace-nowrap text-medium";
            idTd.textContent = programId;
    
            const nameTd = document.createElement("td");
            nameTd.className = "py-2.5 px-3 text-left text-[rgb(220,220,220)] text-medium whitespace-nowrap";
            nameTd.textContent = programName;
    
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
                    await runProgramAction(programId, "stop");
                    await loadPrograms();
                })
            : createActionLink("Start", "text-[rgb(49,201,80)]", async () => {
                    await runProgramAction(programId, "start");
                    await loadPrograms();
                });
    
            const logsAction = createActionLink("Logs", "text-[rgb(96,165,250)]", () => {
                window.location.href = `/programs/${encodeURIComponent(programId)}/logs`;
            });
    
            const editAction = createActionLink("Edit", "text-[rgb(210,210,210)]", () => {
                window.location.href = `/programs/${encodeURIComponent(programId)}/edit`;
            });
    
            const deleteAction = createActionLink("Delete", "text-[rgb(210,210,210)]", async () => {
                await runProgramAction(programId, "delete", "DELETE");
                await loadPrograms();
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


    // load and display programs
    async function loadPrograms() {
        try {
            const programs = await fetchPrograms();
            renderRows(programs);
        } catch (err) {
            console.error("Failed to fetch programs:", err);
            if (!tbody) return;
            tbody.innerHTML = "";
            const errRow = document.createElement("tr");
            const errCell = document.createElement("td");
            errCell.colSpan = 5;
            errCell.className = "py-3 px-5 text-[rgb(255,90,90)] text-medium whitespace-nowrap";
            errCell.textContent = "Failed to load programs";
            errRow.appendChild(errCell);
            tbody.appendChild(errRow);
        }
    }

    loadPrograms();
});