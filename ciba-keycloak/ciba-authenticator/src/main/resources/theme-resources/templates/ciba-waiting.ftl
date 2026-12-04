<!DOCTYPE html>
<html lang="${(locale.currentLanguageTag)!'de'}">
<head>
    <meta charset="UTF-8">
    <title>${msg("cibaTitle")}</title>
    <script src="${url.resourcesPath}/js/ciba-waiting.js" defer></script>
</head>
<body>
<h1>${msg("cibaWaitingHeading")}</h1>
<p>${msg("cibaWaitingText", cibaCustomerUsername)}</p>
<form id="ciba-check" action="${url.loginAction}" method="post">
    <button type="submit">${msg("cibaWaitingCheck")}</button>
</form>
</body>
</html>
