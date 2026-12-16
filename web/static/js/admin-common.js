(function () {
  "use strict";

  var numberFormat = new Intl.NumberFormat("id-ID");
  var timeFormatter = new Intl.DateTimeFormat("en-GB", {
    timeZone: "Asia/Jakarta",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });
  var dateFormatter = new Intl.DateTimeFormat("id-ID", {
    timeZone: "Asia/Jakarta",
    day: "numeric",
    month: "long",
    year: "numeric",
  });
  var isoFormatter = new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Jakarta",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  });

  var STATUS_LABEL = {
    menunggu_pembayaran: "Menunggu bayar",
    dibayar: "Dibayar",
    diproses: "Diproses",
    siap: "Siap diambil",
    selesai: "Selesai",
    dibatalkan: "Dibatalkan",
  };
  var METODE_LABEL = { tunai: "Tunai", qris: "QRIS", ewallet: "E-Wallet", transfer: "Transfer" };
  var ROLE_LABEL = { admin: "Admin", kasir: "Kasir", barista: "Barista", koki: "Koki" };
  var STATION_LABEL = { bar: "Bar", dapur: "Dapur" };

  function csrfToken() {
    var node = document.querySelector("[data-csrf]");
    return node ? node.getAttribute("data-csrf") || "" : "";
  }

  function rupiah(value) {
    return "Rp" + numberFormat.format(value || 0);
  }

  function angka(value) {
    return numberFormat.format(value || 0);
  }

  function jam(iso) {
    var date = new Date(iso);
    if (!iso || isNaN(date.getTime())) {
      return "--.--";
    }
    return timeFormatter.format(date).replace(":", ".");
  }

  function tanggalLabel(iso) {
    if (!iso) {
      return "-";
    }
    var date = new Date(iso + "T00:00:00+07:00");
    if (isNaN(date.getTime())) {
      return iso;
    }
    return dateFormatter.format(date);
  }

  function todayISO() {
    return isoFormatter.format(new Date());
  }

  function addDaysISO(iso, days) {
    var date = new Date(iso + "T12:00:00+07:00");
    if (isNaN(date.getTime())) {
      return iso;
    }
    date.setDate(date.getDate() + days);
    return isoFormatter.format(date);
  }

  function el(tag, className, text) {
    var node = document.createElement(tag);
    if (className) {
      node.className = className;
    }
    if (text !== undefined && text !== null) {
      node.textContent = text;
    }
    return node;
  }

  function setText(id, text) {
    var node = document.getElementById(id);
    if (node) {
      node.textContent = text;
    }
  }

  function toast(message) {
    var node = document.getElementById("adm-toast");
    if (!node) {
      return;
    }
    node.textContent = message;
    node.classList.add("is-visible");
    if (toast.timer) {
      clearTimeout(toast.timer);
    }
    toast.timer = setTimeout(function () {
      node.classList.remove("is-visible");
    }, 3400);
  }

  function closeModal(id) {
    var modal = document.getElementById(id);
    if (!modal) {
      return;
    }
    modal.hidden = true;
    if (!document.querySelector(".adm-modal:not([hidden])")) {
      document.body.classList.remove("is-modal-open");
    }
  }

  function openModal(id) {
    var modal = document.getElementById(id);
    if (!modal) {
      return;
    }
    modal.hidden = false;
    document.body.classList.add("is-modal-open");
    var focusable = modal.querySelector("input, select, textarea, button:not([data-close-modal])");
    if (focusable) {
      focusable.focus();
    }
  }

  document.addEventListener("click", function (event) {
    var closer = event.target.closest("[data-close-modal]");
    if (closer) {
      var modal = closer.closest(".adm-modal");
      if (modal) {
        closeModal(modal.id);
      }
    }
  });

  document.addEventListener("keydown", function (event) {
    if (event.key !== "Escape") {
      return;
    }
    var open = document.querySelector(".adm-modal:not([hidden])");
    if (open) {
      closeModal(open.id);
    }
  });

  function request(path, options) {
    options = options || {};
    var method = options.method || "GET";
    var headers = { Accept: "application/json" };
    if (options.headers) {
      Object.keys(options.headers).forEach(function (key) {
        headers[key] = options.headers[key];
      });
    }

    var init = { method: method, credentials: "same-origin", cache: "no-store", headers: headers };
    if (options.body !== undefined && options.body !== null) {
      headers["Content-Type"] = "application/json";
      init.body = typeof options.body === "string" ? options.body : JSON.stringify(options.body);
    }
    if (method !== "GET" && method !== "HEAD") {
      headers["X-CSRF-Token"] = csrfToken();
    }

    return fetch(path, init).then(function (response) {
      if (response.status === 401) {
        var next = window.location.pathname + window.location.search;
        window.location.href = "/login?next=" + encodeURIComponent(next);
        throw new Error("sesi berakhir");
      }
      return response.text().then(function (text) {
        var data = null;
        if (text) {
          try {
            data = JSON.parse(text);
          } catch (err) {
            data = null;
          }
        }
        if (!response.ok) {
          var message = (data && data.error) || "Permintaan gagal (" + response.status + ")";
          var error = new Error(message);
          error.status = response.status;
          error.data = data;
          throw error;
        }
        return data;
      });
    });
  }

  function upload(path, formData) {
    var headers = { Accept: "application/json" };
    if (csrfToken()) {
      headers["X-CSRF-Token"] = csrfToken();
    }
    return fetch(path, {
      method: "POST",
      credentials: "same-origin",
      cache: "no-store",
      headers: headers,
      body: formData,
    }).then(function (response) {
      if (response.status === 401) {
        var next = window.location.pathname + window.location.search;
        window.location.href = "/login?next=" + encodeURIComponent(next);
        throw new Error("sesi berakhir");
      }
      return response.text().then(function (text) {
        var data = null;
        if (text) {
          try {
            data = JSON.parse(text);
          } catch (err) {
            data = null;
          }
        }
        if (!response.ok) {
          var message = (data && data.error) || "Permintaan gagal (" + response.status + ")";
          var error = new Error(message);
          error.status = response.status;
          error.data = data;
          throw error;
        }
        return data;
      });
    });
  }

  var clockEls = document.querySelectorAll("[data-clock]");
  function updateClock() {
    var text = timeFormatter.format(new Date()).replace(":", ".") + " WIB";
    clockEls.forEach(function (node) {
      node.textContent = text;
    });
  }
  if (clockEls.length) {
    updateClock();
    setInterval(updateClock, 10000);
  }

  window.KedaiAdmin = {
    STATUS_LABEL: STATUS_LABEL,
    METODE_LABEL: METODE_LABEL,
    ROLE_LABEL: ROLE_LABEL,
    STATION_LABEL: STATION_LABEL,
    csrfToken: csrfToken,
    rupiah: rupiah,
    angka: angka,
    jam: jam,
    tanggalLabel: tanggalLabel,
    todayISO: todayISO,
    addDaysISO: addDaysISO,
    el: el,
    setText: setText,
    toast: toast,
    request: request,
    upload: upload,
    openModal: openModal,
    closeModal: closeModal,
  };
})();
