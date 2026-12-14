(function () {
  "use strict";

  var REFRESH_MS = 10000;

  var numberFormat = new Intl.NumberFormat("id-ID");
  var timeFormatter = new Intl.DateTimeFormat("en-GB", {
    timeZone: "Asia/Jakarta",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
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

  // ---------- Toast ----------
  var toast = document.getElementById("adm-toast");
  var toastTimer = null;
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

  // ---------- Tabel ----------
  function fillTable(id, rows, columns, emptyText, build) {
    var body = document.getElementById(id);
    if (!body) {
      return;
    }
    body.innerHTML = "";

    if (!rows.length) {
      var emptyRow = el("tr");
      var emptyCell = el("td", "adm-empty", emptyText);
      emptyCell.colSpan = columns;
      emptyRow.appendChild(emptyCell);
      body.appendChild(emptyRow);
      return;
    }

    rows.forEach(function (row) {
      var tr = el("tr");
      build(row).forEach(function (cell) {
        var td = el("td", cell.num ? "is-num" : "");
        if (cell.node) {
          td.appendChild(cell.node);
        } else {
          td.textContent = cell.text;
        }
        tr.appendChild(td);
      });
      body.appendChild(tr);
    });
  }

  function render(data) {
    setText("adm-total", rupiah(data.total_penjualan));
    setText("adm-count", numberFormat.format(data.jumlah_pesanan || 0));
    setText("adm-avg", rupiah(data.rata_rata));
    setText("adm-queue", numberFormat.format(data.antrean || 0));

    fillTable("adm-metode", data.per_metode || [], 3, "Belum ada pembayaran.", function (row) {
      return [
        { text: METODE_LABEL[row.metode] || row.metode },
        { text: numberFormat.format(row.jumlah), num: true },
        { text: rupiah(row.total), num: true },
      ];
    });

    fillTable("adm-items", data.item_terlaris || [], 3, "Belum ada penjualan.", function (row) {
      return [
        { text: row.nama },
        { text: numberFormat.format(row.qty), num: true },
        { text: rupiah(row.omzet), num: true },
      ];
    });

    fillTable("adm-orders", data.terbaru || [], 6, "Belum ada pesanan hari ini.", function (row) {
      var badge = el("span", "adm-badge adm-badge--" + row.status, STATUS_LABEL[row.status] || row.status);
      return [
        { text: "#" + row.nomor_label },
        { text: jam(row.dibuat_pada) },
        { text: row.nama_pelanggan || "-" },
        { text: METODE_LABEL[row.metode] || row.metode || "-" },
        { node: badge },
        { text: rupiah(row.total), num: true },
      ];
    });

    setText("adm-updated", "diperbarui " + jam(new Date().toISOString()) + " WIB");
  }

  // ---------- Muat data ----------
  var loading = false;
  var failed = false;

  function load() {
    if (loading) {
      return;
    }
    loading = true;

    fetch("/api/admin/summary", {
      credentials: "same-origin",
      cache: "no-store",
      headers: { Accept: "application/json" },
    })
      .then(function (response) {
        if (response.status === 401 || response.status === 403) {
          window.location.href = "/login?next=%2Fadmin";
          throw new Error("sesi berakhir");
        }
        if (!response.ok) {
          throw new Error("gagal memuat ringkasan");
        }
        return response.json();
      })
      .then(function (data) {
        failed = false;
        render(data);
      })
      .catch(function (err) {
        if (err && err.message === "sesi berakhir") {
          return;
        }
        if (!failed) {
          showToast("Gagal memuat ringkasan. Mencoba lagi…");
        }
        failed = true;
      })
      .finally(function () {
        loading = false;
      });
  }

  load();
  setInterval(function () {
    if (!document.hidden) {
      load();
    }
  }, REFRESH_MS);
  document.addEventListener("visibilitychange", function () {
    if (!document.hidden) {
      load();
    }
  });
})();