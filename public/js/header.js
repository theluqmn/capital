document.addEventListener("DOMContentLoaded", () => {
    // ini variables
    const navOverviewButton = document.getElementById("nav-overview");
    const navProgramsButton = document.getElementById("nav-programs");
    const navTasksButton = document.getElementById("nav-tasks");
    const navTerminalsButton = document.getElementById("nav-terminals");
    const navFilesButton = document.getElementById("nav-files");
    const navSettingsButton = document.getElementById("nav-settings");

    const navItems = [
        { id: "nav-overview", path: "/capital/overview" },
        { id: "nav-programs", path: "/capital/programs" },
        { id: "nav-tasks", path: "/capital/tasks" },
        { id: "nav-terminals", path: "/capital/terminals" },
        { id: "nav-files", path: "/capital/files" },
        { id: "nav-settings", path: "/capital/settings" },
    ];
    
    const currentPath = window.location.pathname.replace(/\/+$/, "") || "/";

    // make the buttons clicky click
    navOverviewButton?.addEventListener("click", () => { window.location.href = "/capital/overview"; });
    navProgramsButton?.addEventListener("click", () => { window.location.href = "/capital/programs"; });
    navTasksButton?.addEventListener("click", () => { window.location.href = "/capital/tasks"; });
    navTerminalsButton?.addEventListener("click", () => { window.location.href = "/capital/terminals"; });
    navFilesButton?.addEventListener("click", () => { window.location.href = "/capital/files"; });
    navSettingsButton?.addEventListener("click", () => { window.location.href = "/capital/settings"; });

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
