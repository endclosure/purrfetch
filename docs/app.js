(function () {
  "use strict";

  function flash(button) {
    if (!button) return;
    if (!button.dataset.originalLabel) {
      button.dataset.originalLabel = button.textContent;
    }
    button.textContent = "Copied!";
    button.classList.add("copied");
    window.clearTimeout(button._copyTimer);
    button._copyTimer = window.setTimeout(function () {
      button.textContent = button.dataset.originalLabel || "Copy";
      button.classList.remove("copied");
    }, 1500);
  }

  function fallbackCopy(text) {
    var area = document.createElement("textarea");
    area.value = text;
    area.setAttribute("readonly", "");
    area.style.position = "fixed";
    area.style.top = "-1000px";
    area.style.opacity = "0";
    document.body.appendChild(area);
    area.select();
    try {
      document.execCommand("copy");
    } finally {
      area.remove();
    }
  }

  function copyText(text, button) {
    if (navigator.clipboard && window.isSecureContext) {
      navigator.clipboard.writeText(text).then(function () {
        flash(button);
      }).catch(function () {
        fallbackCopy(text);
        flash(button);
      });
      return;
    }
    fallbackCopy(text);
    flash(button);
  }

  function codeText(target) {
    return target.innerText.replace(/\s+$/, "");
  }

  document.querySelectorAll("[data-copy]").forEach(function (button) {
    button.addEventListener("click", function () {
      var target = document.querySelector(button.getAttribute("data-copy"));
      if (!target) return;
      copyText(codeText(target), button);
    });
  });

  

  function activateTab(root, name, focus) {
    root.querySelectorAll("[data-tab]").forEach(function (tab) {
      var selected = tab.getAttribute("data-tab") === name;
      tab.setAttribute("aria-selected", selected ? "true" : "false");
      tab.tabIndex = selected ? 0 : -1;
      if (selected && focus) tab.focus();
    });
    root.querySelectorAll("[data-panel]").forEach(function (panel) {
      panel.hidden = panel.getAttribute("data-panel") !== name;
    });
  }

  document.querySelectorAll("[data-tabs]").forEach(function (root) {
    var tabs = Array.prototype.slice.call(root.querySelectorAll("[data-tab]"));
    tabs.forEach(function (tab) {
      tab.addEventListener("click", function () {
        activateTab(root, tab.getAttribute("data-tab"), false);
      });
      tab.addEventListener("keydown", function (event) {
        var index = tabs.indexOf(tab);
        var next = -1;
        if (event.key === "ArrowRight") next = (index + 1) % tabs.length;
        else if (event.key === "ArrowLeft") next = (index - 1 + tabs.length) % tabs.length;
        else if (event.key === "Home") next = 0;
        else if (event.key === "End") next = tabs.length - 1;
        if (next < 0) return;
        event.preventDefault();
        activateTab(root, tabs[next].getAttribute("data-tab"), true);
      });
    });
  });

  document.querySelectorAll("[data-open-tab]").forEach(function (link) {
    link.addEventListener("click", function () {
      var root = document.querySelector("[data-tabs]");
      if (root) activateTab(root, link.getAttribute("data-open-tab"), false);
    });
  });

  var requestedTab = new URLSearchParams(window.location.search).get("tab");
  if (requestedTab) {
    var tabRoot = document.querySelector("[data-tabs]");
    if (tabRoot) activateTab(tabRoot, requestedTab, false);
  }

  

  var logoSelect = document.getElementById("cfg-logo");
  var logoCustom = document.getElementById("cfg-logo-custom");
  var logoCustomField = document.getElementById("cfg-logo-custom-field");
  var colorToggle = document.getElementById("cfg-color");
  var moduleBoxes = Array.prototype.slice.call(
    document.querySelectorAll("#cfg-modules input[type=checkbox]")
  );
  var jsonCode = document.querySelector("#cfg-json code");
  var commandCode = document.querySelector("#cfg-command code");
  var emptyHint = document.getElementById("cfg-empty-hint");
  var resetButton = document.getElementById("cfg-reset");
  var copyButton = document.getElementById("cfg-copy");
  var downloadButton = document.getElementById("cfg-download");

  var PRESETS = {
    min: ["os", "host", "kernel", "uptime", "shell", "cpu", "memory"],
    starter: ["os", "host", "kernel", "uptime", "packages", "shell", "de", "wm", "cpu", "gpu", "memory", "disk"],
    all: moduleBoxes.map(function (box) { return box.value; })
  };

  function selectedModules() {
    return moduleBoxes.filter(function (box) { return box.checked; }).map(function (box) {
      return box.value;
    });
  }

  function logoValue() {
    if (!logoSelect) return "auto";
    if (logoSelect.value !== "__custom") return logoSelect.value;
    var custom = logoCustom ? logoCustom.value.trim() : "";
    return custom || "auto";
  }

  function buildConfig() {
    var structure = selectedModules().join(":");
    var config = {
      logo: logoValue(),
      color: colorToggle ? colorToggle.checked : true
    };
    if (structure) {
      config.structure = structure;
    }
    return { config: config, structure: structure };
  }

  function jsonText() {
    return JSON.stringify(buildConfig().config, null, 2);
  }

  function render() {
    if (!jsonCode) return;
    var built = buildConfig();
    jsonCode.textContent = JSON.stringify(built.config, null, 2);
    if (commandCode) {
      commandCode.textContent = built.structure
        ? 'purrfetch -s "' + built.structure + '"'
        : "purrfetch";
    }
    if (emptyHint) emptyHint.hidden = built.structure !== "";
  }

  function applyPreset(name) {
    var preset = PRESETS[name];
    if (!preset) return;
    moduleBoxes.forEach(function (box) {
      box.checked = preset.indexOf(box.value) !== -1;
    });
    render();
  }

  moduleBoxes.forEach(function (box) {
    box.addEventListener("change", render);
  });

  if (logoSelect) {
    logoSelect.addEventListener("change", function () {
      var custom = logoSelect.value === "__custom";
      if (logoCustomField) logoCustomField.hidden = !custom;
      if (custom && logoCustom) logoCustom.focus();
      render();
    });
  }

  if (logoCustom) logoCustom.addEventListener("input", render);
  if (colorToggle) colorToggle.addEventListener("change", render);

  document.querySelectorAll("[data-preset]").forEach(function (button) {
    button.addEventListener("click", function () {
      applyPreset(button.getAttribute("data-preset"));
    });
  });

  if (resetButton) {
    resetButton.addEventListener("click", function () {
      if (logoSelect) logoSelect.value = "auto";
      if (logoCustomField) logoCustomField.hidden = true;
      if (logoCustom) logoCustom.value = "";
      if (colorToggle) colorToggle.checked = true;
      moduleBoxes.forEach(function (box) { box.checked = true; });
      render();
    });
  }

  if (copyButton) {
    copyButton.addEventListener("click", function () {
      copyText(jsonText() + "\n", copyButton);
    });
  }

  if (downloadButton) {
    downloadButton.addEventListener("click", function () {
      var blob = new Blob([jsonText() + "\n"], { type: "application/json" });
      var url = URL.createObjectURL(blob);
      var link = document.createElement("a");
      link.href = url;
      link.download = "config.json";
      document.body.appendChild(link);
      link.click();
      link.remove();
      window.setTimeout(function () { URL.revokeObjectURL(url); }, 1000);
      flash(downloadButton);
    });
  }

  render();

  

  var searchInput = document.getElementById("docs-search");
  var sideNav = document.getElementById("side-nav");
  var searchEmpty = document.getElementById("search-empty");
  var navGroups = sideNav ? Array.prototype.slice.call(sideNav.querySelectorAll(".nav-group")) : [];

  function filterNav() {
    if (!searchInput) return;
    var query = searchInput.value.trim().toLowerCase();
    var any = false;

    navGroups.forEach(function (group) {
      var links = Array.prototype.slice.call(group.querySelectorAll("a[data-nav]"));
      var hits = 0;

      links.forEach(function (link) {
        var text = (link.textContent + " " + (link.dataset.search || "")).toLowerCase();
        var match = !query || text.indexOf(query) !== -1;
        link.hidden = !match;
        if (match) hits += 1;
      });

      group.hidden = !!query && hits === 0;
      if (query) group.open = true;
      if (hits > 0) any = true;
    });

    if (searchEmpty) searchEmpty.hidden = any || !query;
  }

  if (searchInput) {
    searchInput.addEventListener("input", filterNav);
    searchInput.addEventListener("keydown", function (event) {
      if (event.key === "Escape") {
        if (searchInput.value) {
          searchInput.value = "";
          filterNav();
        } else {
          searchInput.blur();
        }
        event.stopPropagation();
      }
    });
  }

  document.addEventListener("keydown", function (event) {
    var target = event.target;
    var typing = target && (
      target.tagName === "INPUT" ||
      target.tagName === "TEXTAREA" ||
      target.tagName === "SELECT" ||
      target.isContentEditable
    );

    if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "k") {
      event.preventDefault();
      openDrawer();
      if (searchInput) {
        searchInput.focus();
        searchInput.select();
      }
      return;
    }

    if (!typing && event.key === "/") {
      event.preventDefault();
      openDrawer();
      if (searchInput) searchInput.focus();
    }
  });

  

  var menuButton = document.getElementById("menu-btn");
  var overlay = document.getElementById("overlay");
  var sidebar = document.getElementById("sidebar");
  var drawerQuery = window.matchMedia("(max-width: 1024px)");

  function openDrawer() {
    if (!drawerQuery.matches || !sidebar) return;
    document.body.classList.add("nav-open");
    if (overlay) overlay.hidden = false;
    if (menuButton) menuButton.setAttribute("aria-expanded", "true");
  }

  function closeDrawer(returnFocus) {
    document.body.classList.remove("nav-open");
    if (overlay) overlay.hidden = true;
    if (menuButton) {
      menuButton.setAttribute("aria-expanded", "false");
      if (returnFocus) menuButton.focus();
    }
  }

  if (menuButton) {
    menuButton.addEventListener("click", function () {
      if (document.body.classList.contains("nav-open")) closeDrawer(true);
      else openDrawer();
    });
  }

  if (overlay) overlay.addEventListener("click", function () { closeDrawer(true); });

  document.addEventListener("keydown", function (event) {
    if (event.key === "Escape" && document.body.classList.contains("nav-open")) {
      closeDrawer(true);
    }
  });

  if (sidebar) {
    sidebar.addEventListener("click", function (event) {
      if (event.target.closest("a") && drawerQuery.matches) closeDrawer(false);
    });
  }

  if (drawerQuery.addEventListener) {
    drawerQuery.addEventListener("change", function (event) {
      if (!event.matches) closeDrawer(false);
    });
  }

})();
