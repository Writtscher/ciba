<!DOCTYPE html>
<html lang="${(locale.currentLanguageTag)!'de'}">
<head>
    <meta charset="UTF-8">
    <title>${msg("cibaTitle")}</title>
</head>
<body>
<h1>${msg("cibaUsernameHeading")}</h1>
<#if message?? && message.type == "error">
    <p style="color: red">${kcSanitize(message.summary)?no_esc}</p>
</#if>
<form action="${url.loginAction}" method="post">
    <label for="username">${msg("cibaUsernameLabel")}</label>
    <input id="username" name="username" type="text" autofocus autocomplete="off">
    <button type="submit">${msg("cibaUsernameSubmit")}</button>
</form>
</body>
</html>
