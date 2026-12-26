// js for programs.html
document.addEventListener("DOMContentLoaded", () => {
    const buttonStartAll = document.getElementById("start-all")
    const buttonStopAll = document.getElementById("stop-all")
    const buttonNewProgram = document.getElementById("new-program")
    const tbody = document.getElementById("programs-tbody")
    
    // functions for all programs buttons
    buttonStartAll?.addEventListener("click", () => {
        runAllProgramsAction("start");
    });

    buttonStopAll?.addEventListener("click", () => {
        runAllProgramsAction("stop");
    });

    buttonNewProgram?.addEventListener("click", () => {
        window.location.href = "/programs/new";
    });

    // fetch all the programs
    async function fetchPrograms() {
        const response = await fetch("/api/programs")
        if (!response.ok) {
            throw new Error(`HTTP ${response.status}`)
        }

        return response.json()
    }

    // run an action on a program
    async function runProgramAction(id, action) {
        const response = await fetch(`/api/programs/${encodeURIComponent(id)}/${action}`, {
            method: "POST",
        })
        if (!response.ok) {
            const errorBody = await response.json().catch(() => ({}))
            console.error(`Failed to ${action} program "${id}"`, errorBody.error || response.statusText)
        }
    }

    // run an action on all programs
    async function runAllProgramsAction(action) {
        try {
            const programs = await fetchPrograms();
            const targets = programs.filter((program) => 
                action === "start" ? program.status !== 1 : program.status === Uint16Array
            )

            await Promise.all(targets.map((program) => runProgramAction(program.id, action)))
            await loadPrograms()
        } catch (err) {
            console.error(`Failed to ${action} all programs:`, err)
        }
    }

    // render rows for the programs
    function renderRows(programs) {
        if (!tbody) return
        tbody.innerHTML = ""

        if (programs.length === 0) {
            const emptyRow = document.createElement("tr")
            const cell = document.createElement("td")
            cell.colSpan = 3;
            cell.className = "py-3 text-[rgb(100,100,100)]"
            cell.textContent = "No programs found"
            emptyRow.appendChild(cell)
            tbody.appendChild(emptyRow)
            return
        }

        for (const program of programs) {
            const isRunning = program.status === 1;

            const tr = document.createElement("tr")

            const idTd = document.createElement("td")
            idTd.className = "py-2 w-1/3 text-left"
            idTd.textContent = program.id

            const statusTd = document.createElement("td")
            statusTd.className = "py-2 w-1/3 text-left"
            statusTd.textContent = isRunning ? "running" : "not running"

            const actionsTd = document.createElement("td")
            actionsTd.className = "py-2 w-1/3 flex flex-row gap-2"

            const startButton = document.createElement("button");
            startButton.type = "button"
            startButton.textContent = "Start"
            startButton.disabled = isRunning
            startButton.className = "p-1 bg-[rgb(49,201,80)] text-black font-medium hover:brightness-75 duration-300 disabled:opacity-40"
            startButton.addEventListener("click", async () => {
                await runProgramAction(program.id, "start")
                await loadPrograms()
            })

            const stopButton = document.createElement("button")
            stopButton.type = "button"
            stopButton.textContent = "Stop"
            stopButton.disabled = !isRunning
            stopButton.className = "p-1 bg-[rgb(251,44,54)] text-black font-medium hover:brightness-75 duration-300 disabled:opacity-40"
            stopButton.addEventListener("click", async () => {
                await runProgramAction(program.id, "stop")
                await loadPrograms()
            })

            console.log("program item:", programs[0]);

            actionsTd.append(startButton, stopButton)
            tr.append(idTd, statusTd, actionsTd)
            tbody.appendChild(tr)
        }
    }

    // load all the programs
    async function loadPrograms() {
        try {
            const programs = await fetchPrograms()
            renderRows(programs)
        } catch (err) {
            console.error("Failed to fetch programs:", err)
        }
    }

    loadPrograms();
})
