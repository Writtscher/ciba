<!DOCTYPE html>
<html lang="de">
<head>
    <meta charset="UTF-8">
    <title>CIBA</title>
</head>
<body>
<h1>Als Kunde anmelden</h1>
<#if cibaError??>
    <p style="color: red">${cibaError}</p>
</#if>
<form action="${url.loginAction}" method="post">
    <label for="username">Benutzername des Kunden</label>
    <input id="username" name="username" type="text" autofocus autocomplete="off">
    <button type="submit">Anmeldung anfragen</button>
</form>
</body>
</html>
