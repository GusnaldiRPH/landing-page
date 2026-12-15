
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

  // =========================================
  // FUNGSI TABEL
  // =========================================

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

  // =========================================
  // FUNGSI SVG
  // =========================================

  function svgEl(tag, attrs) {
    var node = document.createElementNS(
      "http://www.w3.org/2000/svg",
      tag
    );

    if (attrs) {
      Object.keys(attrs).forEach(function (key) {
        node.setAttribute(key, String(attrs[key]));
      });
    }

    return node;
  }

  // =========================================
  // GRAFIK PENJUALAN
  // =========================================

  function renderChart(days) {
    var chart = document.getElementById("adm-report-chart");
    var note = document.getElementById("adm-report-chart-note");

    if (!chart) {
      return;
    }

    chart.innerHTML = "";

    // Mencari penjualan tertinggi
    var max = 0;

    days.forEach(function (day) {
      if (day.total > max) {
        max = day.total;
      }
    });

    if (note) {
      note.textContent = max > 0
        ? "Tertinggi " + K.rupiah(max)
        : "Belum ada penjualan.";
    }

    if (!days.length) {
      chart.appendChild(
        K.el("p", "adm-empty", "Belum ada data.")
      );

      return;
    }

    // Ukuran grafik
    var padLeft = 18;
    var padRight = 18;
    var padTop = 16;
    var padBottom = 26;

    var height = 176;
    var plotHeight = height - padTop - padBottom;

    var minWidth = Math.max(520, days.length * 36);
    var plotWidth = minWidth - padLeft - padRight;

    var wrap = K.el("div", "adm-line-chart");

    var svg = svgEl("svg", {
      class: "adm-line-chart__svg",
      viewBox: "0 0 " + minWidth + " " + height,
      preserveAspectRatio: "none",
      role: "presentation"
    });

    svg.style.minWidth = minWidth + "px";

    // =====================================
    // GRADIENT AREA
    // =====================================

    var defs = svgEl("defs");

    var grad = svgEl("linearGradient", {
      id: "adm-line-grad",
      x1: "0",
      y1: "0",
      x2: "0",
      y2: "1"
    });

    grad.appendChild(svgEl("stop", {
      offset: "0%",
      "stop-color": "#4a6b4f",
      "stop-opacity": "0.24"
    }));

    grad.appendChild(svgEl("stop", {
      offset: "100%",
      "stop-color": "#4a6b4f",
      "stop-opacity": "0.02"
    }));

    defs.appendChild(grad);
    svg.appendChild(defs);

    // =====================================
    // GARIS BANTU HORIZONTAL
    // =====================================

    [0, 0.5, 1].forEach(function (step) {
      var gy = padTop + plotHeight * step;

      svg.appendChild(svgEl("line", {
        class: "adm-line-chart__grid",
        x1: padLeft,
        y1: gy,
        x2: minWidth - padRight,
        y2: gy
      }));
    });

    // =====================================
    // MEMBUAT TITIK GRAFIK
    // =====================================

    var baseY = padTop + plotHeight;

    var points = days.map(function (day, index) {

      var x;

      if (days.length === 1) {
        // SATU HARI: titik berada di ujung kanan
        x = minWidth - padRight;
      } else {
        // BEBERAPA HARI: posisi normal
        x = padLeft +
          (index / (days.length - 1)) * plotWidth;
      }

      var ratio = max > 0
        ? day.total / max
        : 0;

      var y = padTop + plotHeight - ratio * plotHeight;

      return {
        x: x,
        y: y,
        day: day
      };
    });

    // =====================================
    // AREA DI BAWAH GRAFIK
    // =====================================

    var areaParts;

    if (points.length === 1) {

      // Area satu hari dimulai dari nol
      areaParts = [
        "M", padLeft, baseY,
        "L", points[0].x, points[0].y,
        "L", points[0].x, baseY,
        "Z"
      ];

    } else {

      areaParts = [
        "M",
        points[0].x.toFixed(1),
        baseY.toFixed(1)
      ];

      points.forEach(function (pt) {
        areaParts.push(
          "L",
          pt.x.toFixed(1),
          pt.y.toFixed(1)
        );
      });

      areaParts.push(
        "L",
        points[points.length - 1].x.toFixed(1),
        baseY.toFixed(1),
        "Z"
      );
    }

    svg.appendChild(svgEl("path", {
      class: "adm-line-chart__area",
      d: areaParts.join(" "),
      fill: "url(#adm-line-grad)"
    }));

    // =====================================
    // GARIS UTAMA
    // =====================================

    if (points.length > 1) {

      // Grafik 7 dan 30 hari
      var lineParts = points.map(function (pt, i) {
        return (i === 0 ? "M" : "L") +
          pt.x.toFixed(1) + " " +
          pt.y.toFixed(1);
      });

      svg.appendChild(svgEl("path", {
        class: "adm-line-chart__line",
        d: lineParts.join(" ")
      }));

    } else if (points.length === 1) {

      // Grafik satu hari:
      // Mulai dari Rp0 di kiri bawah
      // Naik menuju nilai penjualan di kanan

      var pt = points[0];

      svg.appendChild(svgEl("path", {
        class: "adm-line-chart__line",
        d:
          "M" + padLeft + " " + baseY +
          " L" + pt.x + " " + pt.y
      }));
    }

    // =====================================
    // TITIK DATA DAN LABEL
    // =====================================

    points.forEach(function (pt) {

      var tooltip =
        K.tanggalLabel(pt.day.tanggal) +
        " · " +
        K.rupiah(pt.day.total);

      var group = svgEl("g", {
        class: "adm-line-chart__point-group"
      });

      var groupTitle = svgEl("title");
      groupTitle.textContent = tooltip;

      group.appendChild(groupTitle);

      // Titik utama
      var dot = svgEl("circle", {
        class:
          "adm-line-chart__dot" +
          (pt.day.total > 0 ? " is-nonzero" : ""),
        cx: pt.x.toFixed(1),
        cy: pt.y.toFixed(1),
        r: pt.day.total > 0 ? "4" : "3"
      });

      // Area interaksi titik
      var hit = svgEl("circle", {
        class: "adm-line-chart__hit",
        cx: pt.x.toFixed(1),
        cy: pt.y.toFixed(1),
        r: "14"
      });

      group.appendChild(dot);
      group.appendChild(hit);

      svg.appendChild(group);

      // Label tanggal
      var label = svgEl("text", {
        class: "adm-line-chart__label",
        x: pt.x.toFixed(1),
        y: height - 6,
        "text-anchor": "middle"
      });

      label.textContent = pt.day.tanggal.slice(8, 10);

      svg.appendChild(label);
    });

    wrap.appendChild(svg);
    chart.appendChild(wrap);
  }

  // =========================================
  // RENDER DATA LAPORAN
  // =========================================

  function render(data) {

    K.setText(
      "adm-report-range",
      K.tanggalLabel(data.dari) +
      " – " +
      K.tanggalLabel(data.sampai)
    );

    K.setText(
      "adm-report-total",
      K.rupiah(data.total_penjualan)
    );

    K.setText(
      "adm-report-count",
      K.angka(data.jumlah_pesanan)
    );

    K.setText(
      "adm-report-avg",
      K.rupiah(data.rata_rata)
    );

    K.setText(
      "adm-report-cancel",
      K.angka(data.dibatalkan)
    );

    K.setText(
      "adm-report-updated",
      "diperbarui " +
      K.jam(new Date().toISOString()) +
      " WIB"
    );

    var days = data.per_hari || [];

    // Grafik
    renderChart(days);

    // =====================================
    // TABEL PENJUALAN PER HARI
    // =====================================

    fillTable(
      "adm-report-days",
      days,
      4,
      "Belum ada data pada rentang ini.",
      function (row) {
        return [
          {
            text: K.tanggalLabel(row.tanggal)
          },
          {
            text: K.angka(row.jumlah_pesanan),
            num: true
          },
          {
            text: K.angka(row.dibatalkan),
            num: true
          },
          {
            text: K.rupiah(row.total),
            num: true
          }
        ];
      }
    );

    // =====================================
    // TABEL METODE PEMBAYARAN
    // =====================================

    fillTable(
      "adm-report-metode",
      data.per_metode || [],
      3,
      "Belum ada pembayaran.",
      function (row) {
        return [
          {
            text: K.METODE_LABEL[row.metode] || row.metode
          },
          {
            text: K.angka(row.jumlah),
            num: true
          },
          {
            text: K.rupiah(row.total),
            num: true
          }
        ];
      }
    );

    // =====================================
    // TABEL ITEM TERLARIS
    // =====================================

    fillTable(
      "adm-report-items",
      data.item_terlaris || [],
      3,
      "Belum ada penjualan.",
      function (row) {
        return [
          {
            text: row.nama
          },
          {
            text: K.angka(row.qty),
            num: true
          },
          {
            text: K.rupiah(row.omzet),
            num: true
          }
        ];
      }
    );

    // =====================================
    // TABEL STATUS PESANAN
    // =====================================

    var statuses = Object.keys(data.per_status || {});

    statuses.sort(function (a, b) {
      return (data.per_status[b] || 0) -
        (data.per_status[a] || 0);
    });

    fillTable(
      "adm-report-status",
      statuses.map(function (status) {
        return {
          status: status,
          jumlah: data.per_status[status]
        };
      }),
      2,
      "Belum ada pesanan.",
      function (row) {
        return [
          {
            node: K.el(
              "span",
              "adm-badge adm-badge--" + row.status,
              K.STATUS_LABEL[row.status] || row.status
            )
          },
          {
            text: K.angka(row.jumlah),
            num: true
          }
        ];
      }
    );
  }

  // =========================================
  // MEMUAT LAPORAN
  // =========================================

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

    K.request(
      "/api/admin/reports?" + params.toString()
    )
      .then(render)
      .catch(function (err) {

        if (err.message !== "sesi berakhir") {
          K.toast(
            err.message || "Gagal memuat laporan."
          );
        }

      })
      .finally(function () {
        loading = false;
      });
  }

  // =========================================
  // FILTER TANGGAL MANUAL
  // =========================================

  if (form) {
    form.addEventListener("submit", function (event) {
      event.preventDefault();
      load();
    });
  }

  // =========================================
  // PRESET HARI INI / 7 HARI / 30 HARI
  // =========================================

  document.querySelectorAll("[data-preset]").forEach(
    function (button) {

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
    }
  );

  // =========================================
  // EKSPOR CSV
  // =========================================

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

      window.location.href =
        "/api/admin/reports/export.csv?" +
        params.toString();
    });
  }

  // =========================================
  // LOAD PERTAMA KALI
  // =========================================

  load();

})();
