/* Studio card templates: small, dependency-free behaviour layer.
   The page is fully usable without this file (links, forms and anchors work
   natively); this only adds sharing, the QR sheet, the lightbox, appointment
   booking and a few polish touches. */
(function () {
  "use strict";
  var doc = document, body = doc.body;
  body.classList.add("sv-js");

  function $(s, r) { return (r || doc).querySelector(s); }
  function $$(s, r) { return [].slice.call((r || doc).querySelectorAll(s)); }

  /* ---- readable text on the accent colour ------------------------------- */
  (function () {
    var cs = getComputedStyle(body);
    if (cs.getPropertyValue("--u-on-accent").trim()) { return; } // owner chose one
    var probe = doc.createElement("i");
    probe.style.cssText = "position:absolute;visibility:hidden;color:" + cs.getPropertyValue("--accent");
    body.appendChild(probe);
    var m = getComputedStyle(probe).color.match(/\d+(\.\d+)?/g);
    body.removeChild(probe);
    if (!m) { return; }
    var l = [m[0], m[1], m[2]].map(function (v) {
      v = v / 255;
      return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4);
    });
    var lum = 0.2126 * l[0] + 0.7152 * l[1] + 0.0722 * l[2];
    // white text needs >= 3.2:1 against the accent (bold button text); otherwise use near-black
    body.style.setProperty("--on-accent", 1.05 / (lum + 0.05) >= 3.2 ? "#ffffff" : "#101418");
  })();

  /* ---- toast ------------------------------------------------------------ */
  var toast = $("#sv-copied"), toastTimer;
  function flash() {
    if (!toast) { return; }
    toast.hidden = false;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(function () { toast.hidden = true; }, 2200);
  }

  /* ---- share ------------------------------------------------------------ */
  function copy(text) {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      return navigator.clipboard.writeText(text);
    }
    return new Promise(function (ok, fail) {
      var t = doc.createElement("textarea");
      t.value = text; t.style.cssText = "position:fixed;opacity:0";
      body.appendChild(t); t.select();
      try { doc.execCommand("copy") ? ok() : fail(); } catch (e) { fail(e); }
      body.removeChild(t);
    });
  }
  $$("[data-sv-share]").forEach(function (btn) {
    btn.addEventListener("click", function () {
      var url = btn.getAttribute("data-url") || location.href;
      var title = btn.getAttribute("data-title") || doc.title;
      if (navigator.share) {
        navigator.share({ title: title, url: url }).catch(function () {});
      } else {
        copy(url).then(flash, function () { window.prompt("", url); });
      }
    });
  });

  /* ---- modals ----------------------------------------------------------- */
  var openModal = null, lastFocus = null;
  function show(m) {
    if (!m) { return; }
    lastFocus = doc.activeElement;
    m.hidden = false; openModal = m;
    body.style.overflow = "hidden";
    var x = $("[data-sv-close]", m); if (x) { x.focus(); }
  }
  function hide() {
    if (!openModal) { return; }
    openModal.hidden = true;
    var stage = $("[data-lb-stage]", openModal);
    if (stage) { stage.innerHTML = ""; }
    openModal = null; body.style.overflow = "";
    if (lastFocus && lastFocus.focus) { lastFocus.focus(); }
  }
  $$("[data-sv-qr]").forEach(function (b) { b.addEventListener("click", function () { show($("#sv-qr")); }); });
  $$(".sv-modal").forEach(function (m) {
    m.addEventListener("click", function (e) {
      if (e.target === m || e.target.closest("[data-sv-close]")) { hide(); }
    });
  });
  doc.addEventListener("keydown", function (e) { if (e.key === "Escape") { hide(); } });

  /* ---- gallery lightbox ------------------------------------------------- */
  var lb = $("#sv-lb");
  $$("[data-sv-lb]").forEach(function (a) {
    a.addEventListener("click", function (e) {
      if (!lb) { return; }
      e.preventDefault();
      var stage = $("[data-lb-stage]", lb), href = a.getAttribute("href"), el;
      if (a.getAttribute("data-kind") === "video") {
        el = doc.createElement("video"); el.controls = true; el.autoplay = true; el.playsInline = true;
      } else {
        el = doc.createElement("img"); el.alt = "";
      }
      el.src = href; stage.innerHTML = ""; stage.appendChild(el);
      show(lb);
    });
  });

  /* ---- language menu closes on outside click ---------------------------- */
  doc.addEventListener("click", function (e) {
    $$("details.sv-lang[open]").forEach(function (d) { if (!d.contains(e.target)) { d.removeAttribute("open"); } });
  });

  /* ---- sticky action bar appears once the main buttons scroll away ------ */
  var sticky = $("[data-sv-sticky]"), cta = $(".sv-cta");
  if (sticky && cta && "IntersectionObserver" in window) {
    new IntersectionObserver(function (en) {
      sticky.classList.toggle("is-in", !en[0].isIntersecting && en[0].boundingClientRect.top < 0);
    }).observe(cta);
  } else if (sticky) { sticky.classList.add("is-in"); }

  /* ---- reveal sections on scroll ---------------------------------------- */
  var secs = $$(".sv-sec");
  if ("IntersectionObserver" in window) {
    var io = new IntersectionObserver(function (en) {
      en.forEach(function (x) { if (x.isIntersecting) { x.target.classList.add("in"); io.unobserve(x.target); } });
    }, { rootMargin: "0px 0px -8% 0px", threshold: 0.05 });
    secs.forEach(function (s) { io.observe(s); });
  } else { secs.forEach(function (s) { s.classList.add("in"); }); }

  /* ---- appointments ----------------------------------------------------- */
  var appt = $("[data-sv-appt]");
  if (appt) {
    var base = appt.getAttribute("data-base");
    var dates = $("[data-dates]", appt), slots = $("[data-slots]", appt);
    var slotsLabel = $("[data-slots-label]", appt), none = $("[data-noslots]", appt);
    var form = $("[data-appt-form]", appt), picked = $("[data-picked]", appt);
    var fDate = $("[data-f-date]", appt), fFrom = $("[data-f-from]", appt), fTo = $("[data-f-to]", appt);

    var getJSON = function (url) {
      return fetch(url, { headers: { Accept: "application/json" }, credentials: "same-origin" })
        .then(function (r) { if (!r.ok) { throw new Error(r.status); } return r.json(); });
    };
    var mark = function (list, el) { $$(".is-on", list).forEach(function (x) { x.classList.remove("is-on"); }); el.classList.add("is-on"); };

    getJSON(base + "/dates").then(function (d) {
      if (!d || !d.dates || !d.dates.length) { return; }
      appt.hidden = false;
      d.dates.forEach(function (it) {
        var b = doc.createElement("button");
        b.type = "button"; b.className = "sv-date";
        b.innerHTML = "<small></small><b></b>";
        b.firstChild.textContent = it.dow || ""; b.lastChild.textContent = it.day || "";
        b.addEventListener("click", function () { pickDate(it, b); });
        dates.appendChild(b);
      });
    }).catch(function () { /* feature unavailable: leave the section hidden */ });

    function pickDate(it, btn) {
      mark(dates, btn);
      form.hidden = true; slots.innerHTML = ""; none.hidden = true; slotsLabel.hidden = true;
      fDate.value = it.value; fFrom.value = ""; fTo.value = "";
      getJSON(base + "/slots?date=" + encodeURIComponent(it.value)).then(function (s) {
        var list = (s && s.slots) || [];
        if (!list.length) { none.hidden = false; return; }
        slotsLabel.hidden = false;
        list.forEach(function (sl) {
          var b = doc.createElement("button");
          b.type = "button"; b.className = "sv-slot"; b.textContent = sl.from;
          b.addEventListener("click", function () {
            mark(slots, b);
            fFrom.value = sl.from; fTo.value = sl.to;
            picked.textContent = (it.dow ? it.dow + " " : "") + it.day + " · " + sl.from + (sl.to ? " – " + sl.to : "");
            form.hidden = false;
            form.scrollIntoView({ behavior: "smooth", block: "nearest" });
          });
          slots.appendChild(b);
        });
      }).catch(function () { none.hidden = false; });
    }
  }
})();
