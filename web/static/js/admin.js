(function () {
  "use strict";

  var K = window.KedaiAdmin;
  if (!K) {
    return;
  }

  var REFRESH_MS = 10000;
  var dateInput = document.getElementById("adm-date");
  var refreshButton = document.getElementById("adm-refresh");
  var loading = false;
  var failed = false;

  function fillTable(id, rows, columns, emptyText, build) {
    var body = document.getElementById(id);
    if (!body) {
      return;
    }
    body.innerHTML = "";

    if (!rows.length) {
      var emptyRow = K.el("tr");
      var emptyCell = K.el("td", "adm-empty", emptyText);
      emptyCell.colSpan = columns;
      emptyRow.appendChild(emptyCell);
      body.appendChild(emptyRow);
      return;
    }

    rows.forEach(function (row) {
      var tr = K.el("tr");
      build(row).forEach(function (cell) {
        var td = K.el("td", cell.num ? "is-num" : "");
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
    K.setText("adm-total", K.rupiah(data.total_penjualan));
    K.setText("adm-count", K.angka(data.jumlah_pesanan));
    K.setText("adm-avg", K.rupiah(data.rata_rata));
    K.setText("adm-queue", K.angka(data.antrean));
    K.setText("adm-tanggal-label", K.tanggalLabel(data.tanggal));

    fillTable("adm-metode", data.per_metode || [], 3, "Belum ada pembayaran.", function (row) {
      return [
        { text: K.METODE_LABEL[row.metode] || row.metode },
        { text: K.angka(row.jumlah), num: true },
        { text: K.rupiah(row.total), num: true },
      ];
    });

    fillTable("adm-items", data.item_terlaris || [], 3, "Belum ada penjualan.", function (row) {
      return [
        { text: row.nama },
        { text: K.angka(row.qty), num: true },
        { text: K.rupiah(row.omzet), num: true },
      ];
    });

    var statuses = Object.keys(data.per_status || {});
    statuses.sort(function (a, b) {
      return (data.per_status[b] || 0) - (data.per_status[a] || 0);
    });
    fillTable(
      "adm-status",
      statuses.map(function (status) {
        return { status: status, jumlah: data.per_status[status] };
      }),
      2,
      "Belum ada pesanan.",
      function (row) {
        return [
          { node: K.el("span", "adm-badge adm-badge--" + row.status, K.STATUS_LABEL[row.status] || row.status) },
          { text: K.angka(row.jumlah), num: true },
        ];
      }
    );

    fillTable("adm-orders", data.terbaru || [], 6, "Belum ada pesanan pada tanggal ini.", function (row) {
      return [
        { text: "#" + row.nomor_label },
        { text: K.jam(row.dibuat_pada) },
        { text: row.nama_pelanggan || "-" },
        { text: K.METODE_LABEL[row.metode] || row.metode || "-" },
        { node: K.el("span", "adm-badge adm-badge--" + row.status, K.STATUS_LABEL[row.status] || row.status) },
        { text: K.rupiah(row.total), num: true },
      ];
    });

    K.setText("adm-updated", "diperbarui " + K.jam(new Date().toISOString()) + " WIB");
  }

  function load() {
    if (loading) {
      return;
    }
    loading = true;
    if (refreshButton) {
      refreshButton.disabled = true;
    }

    var date = dateInput ? dateInput.value : "";
    var url = "/api/admin/summary";
    if (date) {
      url += "?date=" + encodeURIComponent(date);
    }

    K.request(url)
      .then(function (data) {
        failed = false;
        render(data);
      })
      .catch(function (err) {
        if (err && err.message === "sesi berakhir") {
          return;
        }
        if (!failed) {
          K.toast(err.message || "Gagal memuat ringkasan. Mencoba lagi…");
        }
        failed = true;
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

  load();

  setInterval(function () {
    if (document.hidden) {
      return;
    }
    var selected = dateInput ? dateInput.value : "";
    if (!selected || selected === K.todayISO()) {
      load();
    }
  }, REFRESH_MS);

  document.addEventListener("visibilitychange", function () {
    if (!document.hidden) {
      load();
    }
  });
})();
