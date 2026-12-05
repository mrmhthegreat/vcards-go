/* Compatibility shim for the Laravel Ziggy route() helper used by
   vcard-view.js. Only routes that exist in the Go app are mapped; anything
   else fails loudly at the moment of use (never on page load). */
(function () {
  function alias() { return (typeof vcardAlias !== "undefined" && vcardAlias) || window.location.pathname.split("/")[1] || ""; }
  var map = {
    "getCookie": function () { return "/get-cookie"; },
    "vcard.show": function (p) { return "/" + (typeof p === "string" ? p : alias()); },
    "add-contact": function () { return "/" + alias() + "/vcf"; }
  };
  window.route = function (name, params) {
    if (map[name]) { return map[name](params); }
    throw new Error('route("' + name + '") is not available in this build');
  };
})();
