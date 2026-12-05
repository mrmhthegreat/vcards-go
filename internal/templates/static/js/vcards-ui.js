/* vCards Go — progressive enhancement (no external dependencies) */
(function () {
  "use strict";

  // mobile navigation
  var toggle = document.getElementById("navToggle");
  var links = document.getElementById("navLinks");
  var sidebar = document.getElementById("sidebar");
  if (toggle && links) {
    toggle.addEventListener("click", function () {
      links.classList.toggle("open");
    });
  }
  if (toggle && sidebar) {
    toggle.addEventListener("click", function () {
      sidebar.classList.toggle("open");
    });
  }

  // confirm-before-submit forms: <form data-confirm="...">
  document.querySelectorAll("form[data-confirm]").forEach(function (form) {
    form.addEventListener("submit", function (e) {
      if (!window.confirm(form.getAttribute("data-confirm"))) {
        e.preventDefault();
      }
    });
  });

  // auto-hide flash notices
  document.querySelectorAll(".flash").forEach(function (el) {
    setTimeout(function () {
      el.style.transition = "opacity .4s, transform .4s";
      el.style.opacity = "0";
      el.style.transform = "translateY(-6px)";
      setTimeout(function () { el.remove(); }, 420);
    }, 5000);
  });

  // copy helper: <button data-copy="#selector"> or data-copy="text"
  document.querySelectorAll("[data-copy]").forEach(function (btn) {
    btn.addEventListener("click", function () {
      var target = btn.getAttribute("data-copy");
      var text = target;
      var el = document.querySelector(target);
      if (el) { text = el.value || el.textContent; el.select && el.select(); }
      var done = function () {
        var old = btn.textContent;
        btn.textContent = "Copied!";
        setTimeout(function () { btn.textContent = old; }, 1600);
      };
      if (navigator.clipboard && navigator.clipboard.writeText) {
        navigator.clipboard.writeText(text).then(done, done);
      } else {
        var ta = document.createElement("textarea");
        ta.value = text; document.body.appendChild(ta); ta.select();
        try { document.execCommand("copy"); } catch (err) {}
        document.body.removeChild(ta); done();
      }
    });
  });

  // live URL-alias availability check on the builder form
  var aliasInput = document.getElementById("aliasInput");
  var aliasHint = document.getElementById("aliasHint");
  if (aliasInput && aliasHint) {
    aliasInput.addEventListener("input", function () {
      var v = aliasInput.value.trim().toLowerCase().replace(/[^a-z0-9-]+/g, "-").replace(/^-+|-+$/g, "");
      if (v.length < 3) {
        aliasHint.textContent = "At least 3 characters";
        aliasHint.style.color = "";
        return;
      }
      fetch("/check-url-alias-available/" + encodeURIComponent(v))
        .then(function (r) { return r.json(); })
        .then(function (data) {
          aliasHint.textContent = data.available ? v + " is available" : v + " is taken — try another";
          aliasHint.style.color = data.available ? "#059669" : "#dc2626";
        })
        .catch(function () { aliasHint.textContent = ""; });
    });
  }

  // gallery type switcher on the gallery builder
  var galleryType = document.querySelector("select[name=type]");
  if (galleryType) {
    var syncGallery = function () {
      var isImage = galleryType.value === "image";
      var fileField = galleryType.form.querySelector("input[name=image]");
      var linkField = galleryType.form.querySelector("input[name=link]");
      if (fileField) fileField.disabled = !isImage;
      if (linkField) linkField.disabled = isImage;
    };
    galleryType.addEventListener("change", syncGallery);
    syncGallery();
  }
})();

/* appointment booking widget (cards with appointments enabled) */
(function () {
  var wrap = document.querySelector("[data-apt]");
  if (!wrap) return;
  var alias = wrap.getAttribute("data-apt");
  var datesEl = wrap.querySelector('[data-role="dates"]');
  var slotsEl = wrap.querySelector('[data-role="slots"]');
  var form = wrap.querySelector('[data-role="form"]');
  var msg = wrap.querySelector('[data-role="msg"]');
  var fDate = wrap.querySelector('[data-role="date"]');
  var fSlot = wrap.querySelector('[data-role="slot"]');
  var fSlotTo = wrap.querySelector('[data-role="slot-to"]');

  function get(url, cb) {
    var x = new XMLHttpRequest();
    x.open("GET", url);
    x.setRequestHeader("X-Requested-With", "XMLHttpRequest");
    x.onload = function () {
      try { cb(JSON.parse(x.responseText)); } catch (e) { cb(null); }
    };
    x.send();
  }

  function loadDates() {
    get("/" + alias + "/appointments/dates", function (res) {
      if (!res || !res.dates || !res.dates.length) {
        msg.textContent = res && res.message ? res.message : "No availability announced.";
        return;
      }
      datesEl.innerHTML = "";
      res.dates.forEach(function (d, i) {
        var b = document.createElement("button");
        b.type = "button";
        b.className = "vc-apt-date" + (i === 0 ? " on" : "");
        b.innerHTML = "<b>" + d.day + "</b><span>" + d.dow + "</span>";
        b.addEventListener("click", function () {
          datesEl.querySelectorAll(".vc-apt-date").forEach(function (x) { x.classList.remove("on"); });
          b.classList.add("on");
          loadSlots(d.value);
        });
        datesEl.appendChild(b);
      });
      if (res.dates.length) loadSlots(res.dates[0].value);
    });
  }

  function loadSlots(date) {
    slotsEl.innerHTML = '<span class="vc-apt-loading">…</span>';
    form.hidden = true;
    get("/" + alias + "/appointments/slots?date=" + encodeURIComponent(date), function (res) {
      slotsEl.innerHTML = "";
      if (!res || !res.slots) { msg.textContent = "Could not load time slots."; return; }
      if (!res.slots.length) {
        var none = document.createElement("span");
        none.className = "vc-apt-none";
        none.textContent = "Fully booked";
        slotsEl.appendChild(none);
        return;
      }
      res.slots.forEach(function (s) {
        var b = document.createElement("button");
        b.type = "button";
        b.className = "vc-apt-slot";
        b.textContent = s.from;
        b.addEventListener("click", function () {
          slotsEl.querySelectorAll(".vc-apt-slot").forEach(function (x) { x.classList.remove("on"); });
          b.classList.add("on");
          fDate.value = date;
          fSlot.value = s.from;
          fSlotTo.value = s.to;
          form.hidden = false;
          form.scrollIntoView({ behavior: "smooth", block: "nearest" });
        });
        slotsEl.appendChild(b);
      });
    });
  }

  loadDates();
})();

/* template picker: search, filters, selection highlight (builder) */
(function () {
  var picker = document.querySelector("[data-theme-picker]");
  if (!picker) return;
  var thumbs = [].slice.call(picker.querySelectorAll(".theme-thumb"));
  var search = picker.querySelector("[data-picker-search]");
  var chips = [].slice.call(picker.querySelectorAll(".pchip"));
  var countEl = picker.querySelector("[data-picker-count]");
  var emptyEl = picker.querySelector("[data-picker-empty]");
  var pickedEl = document.querySelector("[data-picked-name]");
  var filter = "all";

  function refreshSelection() {
    var sel = picker.querySelector("input[name=template_id]:checked");
    thumbs.forEach(function (el) {
      var on = !!sel && el.getAttribute("data-theme") === sel.value;
      el.classList.toggle("on", on);
      if (on && pickedEl) pickedEl.textContent = el.getAttribute("data-label");
    });
  }

  function apply() {
    var q = search ? search.value.trim().toLowerCase() : "";
    var parts = filter === "all" ? null : filter.split(":");
    var shown = 0;
    thumbs.forEach(function (el) {
      var ok = true;
      if (q && el.getAttribute("data-name").indexOf(q) === -1) ok = false;
      if (ok && parts && el.getAttribute("data-" + parts[0]) !== parts[1]) ok = false;
      el.hidden = !ok;
      if (ok) shown++;
    });
    if (countEl) countEl.textContent = shown + " of " + thumbs.length;
    if (emptyEl) emptyEl.classList.toggle("show", shown === 0);
  }

  picker.addEventListener("change", refreshSelection);
  if (search) search.addEventListener("input", apply);
  chips.forEach(function (chip) {
    chip.addEventListener("click", function () {
      chips.forEach(function (c) { c.classList.remove("on"); });
      chip.classList.add("on");
      filter = chip.getAttribute("data-filter");
      apply();
    });
  });
  refreshSelection();
  apply();
  // bring the currently selected template into view on edit
  var current = picker.querySelector(".theme-thumb.on");
  if (current && current.getBoundingClientRect().top > window.innerHeight) {
    current.scrollIntoView({ block: "center" });
  }
})();

/* builder section nav highlight */
(function () {
  var nav = document.querySelector(".builder-nav");
  if (!nav || !("IntersectionObserver" in window)) return;
  var links = [].slice.call(nav.querySelectorAll("a"));
  var io = new IntersectionObserver(function (entries) {
    entries.forEach(function (e) {
      if (!e.isIntersecting) return;
      links.forEach(function (a) {
        a.classList.toggle("on", a.getAttribute("href") === "#" + e.target.id);
      });
    });
  }, { rootMargin: "-20% 0px -65% 0px" });
  document.querySelectorAll(".builder-section").forEach(function (s) { io.observe(s); });
})();

/* close the mobile sidebar when the overlay is tapped */
(function () {
  var scrim = document.getElementById("scrim");
  var sidebar = document.getElementById("sidebar");
  if (!scrim || !sidebar) return;
  scrim.addEventListener("click", function () { sidebar.classList.remove("open"); });
})();
