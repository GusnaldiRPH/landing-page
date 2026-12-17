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

  var STATUS_LABEL = {
    menunggu_pembayaran: "Menunggu bayar",
    dibayar: "Dibayar",
    diproses: "Diproses",
    siap: "Siap diambil",
    selesai: "Selesai",
    dibatalkan: "Dibatalkan",
  };
  var TIPE_LABEL = { dine_in: "Dine in", take_away: "Bawa pulang" };
  var METODE_LABEL = { tunai: "Tunai", qris: "QRIS", ewallet: "E-Wallet", transfer: "Transfer" };

  var dateInput = document.getElementById("riwayat-date");
  var refreshButton = document.getElementById("riwayat-refresh");
  var rowsBody = document.getElementById("riwayat-rows");
  var toast = document.getElementById("pos-toast");
  var shell = document.querySelector(".pos-shell");
  var csrfToken = shell ? shell.getAttribute("data-csrf") || "" : "";
  var toastTimer = null;
  var loading = false;

  function rupiah(value) {
    return "Rp" + numberFormat.format(value || 0);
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

  function showToast(message) {
    if (!toast) {
      return;
    }
    toast.textContent = message;
    toast.classList.add("is-visible");
    if (toastTimer) {
      clearTimeout(toastTimer);
    }
    toastTimer = setTimeout(function () {
      toast.classList.remove("is-visible");
    }, 3200);
  }

  // ---------- Jam live WIB ----------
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

  // ---------- Tabel ----------
  function fillTable(rows) {
    if (!rowsBody) {
      return;
    }
    rowsBody.innerHTML = "";

    if (!rows.length) {
      var emptyRow = el("tr");
      var emptyCell = el("td", "adm-empty", "Belum ada pesanan pada tanggal ini.");
      emptyCell.colSpan = 9;
      emptyRow.appendChild(emptyCell);
      rowsBody.appendChild(emptyRow);
      return;
    }

    rows.forEach(function (order) {
      var tr = el("tr");

      tr.appendChild(el("td", "", "#" + (order.nomor_label || "-")));
      tr.appendChild(el("td", "", jam(order.dibuat_pada)));
      tr.appendChild(el("td", "", order.nama_pelanggan || "-"));
      tr.appendChild(el("td", "", TIPE_LABEL[order.tipe] || order.tipe || "-"));

      var itemText = (order.items || [])
        .map(function (item) {
          return (item.qty || 0) + "× " + (item.nama || "");
        })
        .join(", ");
      tr.appendChild(el("td", "riwayat-items", itemText || "-"));

      tr.appendChild(el("td", "", METODE_LABEL[order.metode] || order.metode || "-"));

      var statusCell = el("td");
      statusCell.appendChild(
        el("span", "adm-badge adm-badge--" + order.status, STATUS_LABEL[order.status] || order.status)
      );
      tr.appendChild(statusCell);

      tr.appendChild(el("td", "is-num", rupiah(order.total)));

      var actionCell = el("td");
      if (order.bisa_refund) {
        var refund = el("button", "riwayat-refund", "Refund");
        refund.type = "button";
        refund.setAttribute("data-refund", String(order.order_id));
        actionCell.appendChild(refund);
      } else {
        actionCell.textContent = "-";
      }
      tr.appendChild(actionCell);

      rowsBody.appendChild(tr);
    });
  }

  function render(data) {
    var summary = data.ringkasan || {};
    var orders = data.orders || [];

    setText("riwayat-tanggal", tanggalLabel(data.tanggal));
    setText("riwayat-total", rupiah(summary.total));
    setText("riwayat-jumlah", numberFormat.format(summary.jumlah_pesanan || 0));
    setText("riwayat-tunai", rupiah(summary.tunai));
    setText("riwayat-qris", rupiah(summary.qris));
    setText("riwayat-batal", numberFormat.format(summary.dibatalkan || 0));
    setText("riwayat-jumlah-label", numberFormat.format(orders.length) + " pesanan");
    setText("riwayat-updated", "diperbarui " + jam(new Date().toISOString()) + " WIB");

    fillTable(orders);
  }

  function refundOrder(orderID, button) {
    var alasan = window.prompt("Alasan refund untuk pesanan ini (wajib diisi):");
    if (alasan === null) {
      return;
    }
    alasan = alasan.trim();
    if (!alasan) {
      showToast("Alasan refund wajib diisi.");
      return;
    }
    if (!window.confirm("Refund penuh pesanan ini? Tindakan ini tidak bisa dibatalkan.")) {
      return;
    }

    button.disabled = true;
    fetch("/api/orders/" + encodeURIComponent(orderID) + "/refund", {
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
          showToast(result.body && result.body.error ? result.body.error : "Gagal melakukan refund.");
          button.disabled = false;
          return;
        }
        showToast("Pesanan direfund.");
        load();
      })
      .catch(function () {
        showToast("Tidak bisa menghubungi server.");
        button.disabled = false;
      });
  }

  // ---------- Muat data ----------
  function load() {
    if (!rowsBody || loading) {
      return;
    }
    loading = true;
    if (refreshButton) {
      refreshButton.disabled = true;
    }

    var date = dateInput ? dateInput.value : "";
    var url = "/api/orders?scope=history";
    if (date) {
      url += "&date=" + encodeURIComponent(date);
    }

    fetch(url, {
      credentials: "same-origin",
      cache: "no-store",
      headers: { Accept: "application/json" },
    })
      .then(function (response) {
        if (response.status === 401 || response.status === 403) {
          window.location.href = "/login?next=%2Fkasir%2Friwayat";
          throw new Error("sesi berakhir");
        }
        if (!response.ok) {
          throw new Error("gagal memuat riwayat");
        }
        return response.json();
      })
      .then(function (data) {
        render(data);
      })
      .catch(function (err) {
        if (err && err.message === "sesi berakhir") {
          return;
        }
        showToast("Gagal memuat riwayat. Coba lagi.");
      })
      .finally(function () {
        loading = false;
        if (refreshButton) {
          refreshButton.disabled = false;
        }
      });
  }

  if (dateInput) {
    dateInput.addEventListener("change", load);
  }
  if (refreshButton) {
    refreshButton.addEventListener("click", load);
  }
  if (rowsBody) {
    rowsBody.addEventListener("click", function (event) {
      var button = event.target.closest("[data-refund]");
      if (!button) {
        return;
      }
      refundOrder(button.getAttribute("data-refund"), button);
    });
  }

  load();
})();
