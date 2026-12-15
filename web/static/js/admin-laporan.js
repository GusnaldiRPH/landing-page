(function () {
  "use strict";

  var K = window.KedaiAdmin;
  if (!K) {
    return;
  }

  var form = document.getElementById("adm-report-form");
  var fromInput = document.getElementById("adm-report-from");
  var toInput = document.getElementById("adm-report-to");
  var exportButton = document.getElementById("adm-report-export");
  var loading = false;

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

  function renderChart(days) {
    var chart = document.getElementById("adm-report-chart");
    var note = document.getElementById("adm-report-chart-note");
    if (!chart) {
      return;
    }
    chart.innerHTML = "";

    var max = 0;
    days.forEach(function (day) {
      if (day.total > max) {
        max = day.total;
      }
    });

    if (note) {
      note.textContent = max > 0 ? "Tertinggi " + K.rupiah(max) : "Belum ada penjualan.";
    }

    if (!days.length) {
      chart.appendChild(K.el("p", "adm-empty", "Belum ada data."));
      return;
    }

    days.forEach(function (day) {
      var column = K.el("div", "adm-bar");
      column.title = K.tanggalLabel(day.tanggal) + " · " + K.rupiah(day.total);

      var track = K.el("div", "adm-bar__track");
      var fill = K.el("div", "adm-bar__fill");
      var ratio = max > 0 ? day.total / max : 0;
      fill.style.height = Math.max(ratio * 100, day.total > 0 ? 3 : 0) + "%";
      track.appendChild(fill);

      var label = K.el("span", "adm-bar__label", day.tanggal.slice(8, 10));
      column.appendChild(track);
      column.appendChild(label);
      chart.appendChild(column);
    });
  }

  function render(data) {
    K.setText("adm-report-range", K.tanggalLabel(data.dari) + " – " + K.tanggalLabel(data.sampai));
    K.setText("adm-report-total", K.rupiah(data.total_penjualan));
    K.setText("adm-report-count", K.angka(data.jumlah_pesanan));
    K.setText("adm-report-avg", K.rupiah(data.rata_rata));
    K.setText("adm-report-cancel", K.angka(data.dibatalkan));
    K.setText("adm-report-updated", "diperbarui " + K.jam(new Date().toISOString()) + " WIB");

    var days = data.per_hari || [];
    renderChart(days);

    fillTable("adm-report-days", days, 4, "Belum ada data pada rentang ini.", function (row) {
      return [
        { text: K.tanggalLabel(row.tanggal) },
        { text: K.angka(row.jumlah_pesanan), num: true },
        { text: K.angka(row.dibatalkan), num: true },
        { text: K.rupiah(row.total), num: true },
      ];
    });

    fillTable("adm-report-metode", data.per_metode || [], 3, "Belum ada pembayaran.", function (row) {
      return [
        { text: K.METODE_LABEL[row.metode] || row.metode },
        { text: K.angka(row.jumlah), num: true },
        { text: K.rupiah(row.total), num: true },
      ];
    });

    fillTable("adm-report-items", data.item_terlaris || [], 3, "Belum ada penjualan.", function (row) {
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
      "adm-report-status",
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
  }

  function load() {
    if (loading) {
      return;
    }
    var from = fromInput ? fromInput.value : "";
    var to = toInput ? toInput.value : "";
    if (from && to && from > to) {
      K.toast("Tanggal akhir tidak boleh sebelum tanggal awal.");
      return;
    }

    loading = true;
    var params = new URLSearchParams();
    if (from) {
      params.set("from", from);
    }
    if (to) {
      params.set("to", to);
    }

    K.request("/api/admin/reports?" + params.toString())
      .then(render)
      .catch(function (err) {
        if (err.message !== "sesi berakhir") {
          K.toast(err.message || "Gagal memuat laporan.");
        }
      })
      .finally(function () {
        loading = false;
      });
  }

  if (form) {
    form.addEventListener("submit", function (event) {
      event.preventDefault();
      load();
    });
  }

  document.querySelectorAll("[data-preset]").forEach(function (button) {
    button.addEventListener("click", function () {
      var preset = button.getAttribute("data-preset");
      var today = K.todayISO();
      var from = today;
      if (preset === "7") {
        from = K.addDaysISO(today, -6);
      } else if (preset === "30") {
        from = K.addDaysISO(today, -29);
      }
      if (fromInput) {
        fromInput.value = from;
      }
      if (toInput) {
        toInput.value = today;
      }
      load();
    });
  });

  if (exportButton) {
    exportButton.addEventListener("click", function () {
      var from = fromInput ? fromInput.value : "";
      var to = toInput ? toInput.value : "";
      var params = new URLSearchParams();
      if (from) {
        params.set("from", from);
      }
      if (to) {
        params.set("to", to);
      }
      window.location.href = "/api/admin/reports/export.csv?" + params.toString();
    });
  }

  load();
})();
