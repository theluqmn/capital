document.addEventListener("DOMContentLoaded", () => {
    // ini variables
    const navOverviewButton = document.getElementById("nav-overview");
    const navProgramsButton = document.getElementById("nav-programs");
    const navTasksButton = document.getElementById("nav-tasks");
    const navTerminalsButton = document.getElementById("nav-terminals");
    const navFilesButton = document.getElementById("nav-files");
    const navSettingsButton = document.getElementById("nav-settings");

    const navItems = [
        { id: "nav-overview", path: "/overview" },
        { id: "nav-programs", path: "/programs" },
        { id: "nav-tasks", path: "/tasks" },
        { id: "nav-terminals", path: "/terminals" },
        { id: "nav-files", path: "/files" },
        { id: "nav-settings", path: "/settings" },
    ];
    
    const currentPath = window.location.pathname.replace(/\/+$/, "") || "/";

    // make the buttons clicky click
    navOverviewButton?.addEventListener("click", () => { window.location.href = "/overview"; });
    navProgramsButton?.addEventListener("click", () => { window.location.href = "/programs"; });
    navTasksButton?.addEventListener("click", () => { window.location.href = "/tasks"; });
    navTerminalsButton?.addEventListener("click", () => { window.location.href = "/terminals"; });
    navFilesButton?.addEventListener("click", () => { window.location.href = "/files"; });
    navSettingsButton?.addEventListener("click", () => { window.location.href = "/settings"; });

    // check if in a corresponding page(s)
    for (const { id, path } of navItems) {
        const button = document.getElementById(id);
        if (!button) continue;

        const isCurrentPage = currentPath === path || currentPath.startsWith(`${path}/`);

        button.classList.toggle("border-white", isCurrentPage);
        button.classList.toggle("border-[rgb(50,50,50)]", !isCurrentPage);
        button.setAttribute("aria-current", isCurrentPage ? "page" : "false");
    }
});
