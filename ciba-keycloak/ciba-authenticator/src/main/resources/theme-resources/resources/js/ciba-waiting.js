// Re-submits the waiting form every 2 seconds, so Keycloak checks whether the customer decided.
setTimeout(function () {
    document.getElementById("ciba-check").submit();
}, 2000);
