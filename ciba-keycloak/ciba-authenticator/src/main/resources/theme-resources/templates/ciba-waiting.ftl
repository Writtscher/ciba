<!DOCTYPE html>
<html lang="de">
<head>
    <meta charset="UTF-8">
    <title>CIBA</title>
</head>
<body>
<h1>Warte auf Bestätigung</h1>
<p>${cibaCustomerUsername} muss die Anmeldung bestätigen.</p>
<form id="ciba-check" action="${url.loginAction}" method="post">
    <button type="submit">Status prüfen</button>
</form>
<script>
    setTimeout(function () { document.getElementById("ciba-check").submit(); }, 2000);
</script>
</body>
</html>
