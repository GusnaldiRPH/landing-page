(function () {
  "use strict";

  var modal = document.getElementById("refund-modal");
  if (!modal) {
    return;
  }

  var form = document.getElementById("refund-form");
  var orderEl = document.getElementById("refund-modal-order");
  var totalEl = document.getElementById("refund-modal-total");
  var reasonEl = document.getElementById("refund-modal-alasan");
  var errorEl = document.getElementById("refund-modal-error");
  var submitBtn = document.getElementById("refund-modal-submit");

  var csrfNode = document.querySelector("[data-csrf]");
  var csrfToken = csrfNode ? csrfNode.getAttribute("data-csrf") || "" : "";
  var numberFormat = new Intl.NumberFormat("id-ID");

  var pending = null;
  var busy = false;

  function formatRupiah(value) {
    return "Rp" + numberFormat.format(value || 0);
  }

  function showError(message) {
    errorEl.textContent = message;
    errorEl.hidden = false;
  }

  function hideError() {
    errorEl.textContent = "";
    errorEl.hidden = true;
  }

  function unlockBody() {
    if (!document.querySelector(".adm-modal:not([hidden])")) {
      document.body.classList.remove("is-modal-open");
    }
  }

  function close() {
    if (busy) {
      return;
    }
    var trigger = pending ? pending.trigger : null;
    modal.hidden = true;
    pending = null;
    unlockBody();
    if (trigger && document.body.contains(trigger)) {
      trigger.focus();
    }
  }

  function open(options) {
    options = options || {};
    if (busy) {
      return;
    }
    pending = {
      orderID: options.orderID,
      onSuccess: options.onSuccess,
      trigger: options.trigger || document.activeElement,
    };

    orderEl.textContent = "#" + (options.nomorLabel || "-");
    if (options.total !== null && options.total !== undefined) {
      totalEl.textContent = formatRupiah(options.total);
      totalEl.hidden = false;
    } else {
      totalEl.hidden = true;
    }

    reasonEl.value = "";
    hideError();
    submitBtn.disabled = false;
    submitBtn.textContent = "Refund penuh";
    modal.hidden = false;
    document.body.classList.add("is-modal-open");
    reasonEl.focus();
  }

  modal.addEventListener("click", function (event) {
    if (event.target.closest("[data-refund-close]")) {
      close();
    }
  });

  document.addEventListener("keydown", function (event) {
    if (event.key === "Escape" && !modal.hidden) {
      close();
    }
  });

  form.addEventListener("submit", function (event) {
    event.preventDefault();
    if (!pending || busy) {
      return;
    }

    var alasan = reasonEl.value.trim();
    if (!alasan) {
      showError("Alasan refund wajib diisi.");
      reasonEl.focus();
      return;
    }
    if (alasan.length > 500) {
      showError("Alasan refund maksimal 500 karakter.");
      reasonEl.focus();
      return;
    }

    hideError();
    busy = true;
    submitBtn.disabled = true;
    submitBtn.textContent = "Memproses…";

    var current = pending;
    fetch("/api/orders/" + encodeURIComponent(current.orderID) + "/refund", {
      method: "POST",
      credentials: "same-origin",
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
        "X-CSRF-Token": csrfToken,
      },
      body: JSON.stringify({ alasan: alasan }),
    })
      .then(function (response) {
        return response
          .json()
          .catch(function () {
            return {};
          })
          .then(function (body) {
            return { ok: response.ok, body: body };
          });
      })
      .then(function (result) {
        if (!result.ok) {
          showError(result.body && result.body.error ? result.body.error : "Gagal melakukan refund.");
          return;
        }
        modal.hidden = true;
        pending = null;
        unlockBody();
        if (current.trigger && document.body.contains(current.trigger)) {
          current.trigger.focus();
        }
        if (typeof current.onSuccess === "function") {
          current.onSuccess(result.body);
        }
      })
      .catch(function () {
        showError("Tidak bisa menghubungi server.");
      })
      .finally(function () {
        busy = false;
        submitBtn.disabled = false;
        submitBtn.textContent = "Refund penuh";
      });
  });

  window.RefundModal = {
    open: open,
    close: close,
  };
})();
