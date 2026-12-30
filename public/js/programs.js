// javascript for /programs
document.addEventListener("DOMContentLoaded", () => {
    const tbody = document.getElementById("programs-tbody");
    const STATUS = {
        1: { label: "Running", cls: "text-[rgb(49,201,80)]", running: true },
        "-1": { label: "Error", cls: "text-[rgb(239,68,68)]", running: false },
        2: { label: "Error", cls: "text-[rgb(239,68,68)]", running: false },
        0: { label: "Not Running", cls: "text-[rgb(130,130,130)]", running: false },
    };

    const api = (url, method = "POST") => fetch(url, { method });

    // get all programs
    const fetchPrograms = async () => {
        const res = await fetch("/api/programs");
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        return res.json();
    };

    // start or stop a program
    const runProgramAction = async (id, action) => {
        const res = await api(`/api/programs/${encodeURIComponent(id)}/${action}`, "POST");
        if (!res.ok) {
            const errBody = await res.json().catch(() => ({}));
            console.error(`Failed to ${action} program "${id}":`, errBody.error || res.statusText);
        }
    };

    // start or stop all programs
    const runAllProgramsAction = async (action) => {
        try {
            const programs = await fetchPrograms();
            const targets = programs.filter((p) => {
                const s = p.status ?? p.Status;
                return action === "start" ? s !== 1 : s === 1;
            });

            await Promise.all(targets.map((p) => runProgramAction(p.id ?? p.Id, action)));
            await loadPrograms();
        } catch (err) {
            console.error(`Failed to ${action} all programs:`, err);
        }
    };

    // delete a program
    const deleteProgram = async (id) => {
        if (!window.confirm(`Confirm deletion of program "${id}"?`)) {
            return;
        }

        const res = await api(`/api/programs/${encodeURIComponent(id)}`, "DELETE");
        if (!res.ok) {
            const errBody = await res.json().catch(() => ({}));
            console.error(`Failed to delete program "${id}":`, errBody.error || res.statusText);
        }
        await loadPrograms();
    };

    const btn = (text, cls, onClick) => {
        const el = document.createElement("button");
        el.type = "button";
        el.textContent = text;
        el.className = `cursor-pointer hover:underline whitespace-nowrap ${cls}`;
        el.onclick = onClick;
        return el;
    };

    const sep = () => Object.assign(document.createElement("span"), {
        textContent: "|",
        className: "text-[rgb(70,70,70)] select-none",
    });

    // render table rows
    const renderRows = (programs) => {
        if (!tbody) return;
        tbody.innerHTML = "";

        if (!Array.isArray(programs) || programs.length === 0) {
            tbody.innerHTML = `<tr><td colspan="5" class="py-3 px-3 text-[rgb(100,100,100)]">No programs found</td></tr>`;
            return;
        }

        for (const program of programs) {
            const id = program.id ?? program.Id ?? "";
            const name = program.name ?? program.Name ?? "";
            const dir = program.directory ?? program.Directory ?? "";
            const st = STATUS[program.status ?? program.Status] ?? STATUS[0];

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
                ? btn("Stop", "text-[rgb(239,68,68)]", async () => {
                    await runProgramAction(id, "stop");
                    await loadPrograms();
                })
                : btn("Start", "text-[rgb(49,201,80)]", async () => {
                    await runProgramAction(id, "start");
                    await loadPrograms();
                });

            const logs = btn("Logs", "text-[rgb(96,165,250)]", () => {
                location.href = `/programs/${encodeURIComponent(id)}/logs`;
            });

            const edit = btn("Edit", "text-[rgb(210,210,210)]", () => {
                location.href = `/programs/${encodeURIComponent(id)}/edit`;
            });

            const del = btn(
                "Delete",
                "transition-colors duration-300 text-[rgb(210,210,210)] hover:text-[rgb(239,68,68)]",
                () => deleteProgram(id)
            );

            actions.append(toggle, sep(), logs, sep(), edit, sep(), del);
            tr.lastElementChild.appendChild(actions);
            tbody.appendChild(tr);
        }
    };

    // load all programs
    const loadPrograms = async () => {
        try {
            renderRows(await fetchPrograms());
        } catch (err) {
            console.error("Failed to fetch programs:", err);
            if (tbody) {
                tbody.innerHTML = `<tr><td colspan="5" class="py-3 px-5 text-[rgb(255,90,90)]">Failed to load programs</td></tr>`;
            }
        }
    };

    document.getElementById("programs-start-all")?.addEventListener("click", () => runAllProgramsAction("start"));
    document.getElementById("programs-stop-all")?.addEventListener("click", () => runAllProgramsAction("stop"));
    document.getElementById("programs-create")?.addEventListener("click", () => {
        location.href = "/programs/create";
    });

    loadPrograms();
});