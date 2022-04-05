
$(document).ready(function () {
    $('button[data-btn=discover-instance]').unbind("click");
    $('button[data-btn=discover-instance]').click(function() {

        if (!$("#discoverHostName").val()) {
            return addAlert("You must enter a host name");
        }
        if (!$("#discoverPort").val()) {
            return addAlert("You must enter a port");
        }
        discover($("#discoverHostName").val(), $("#discoverPort").val())
        return false;
    });
    $("#discoverHostName").focus();
});

function discover(hostname, port) {
  showLoader();
  var uri = "/api/discover/" + hostname + "/" + port;

  $.get(appUrl(uri), function (operationResult) {
    hideLoader();

    if (!operationResult || operationResult.Code === "ERROR" || !operationResult.Details) {
      addAlert(operationResult && operationResult.Message ? operationResult.Message : "Discover failed");
      return;
    }

    var instance = operationResult.Details;
    addInfo(
      'Discovered <a href="' +
        appUrl("/web/search?s=" + instance.Key.Hostname + ":" + instance.Key.Port) +
        '" class="alert-link">' +
        instance.Key.Hostname + ":" + instance.Key.Port +
      "</a>"
    );
  }, "json").fail(function (xhr) {
    hideLoader();

    // xhr may not have responseJSON (network error, html error page, etc.)
    var msg =
      (xhr.responseJSON && (xhr.responseJSON.Message || xhr.responseJSON.message)) ||
      xhr.responseText ||
      "Request failed";
    addAlert(msg);
  });
}
