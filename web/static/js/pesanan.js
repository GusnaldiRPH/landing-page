(function () {
  "use strict";

  var REFRESH_MS = 5000;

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
  var TIPE_LABEL = { dine_in: "Makan di tempat", take_away: "Bawa pulang" };
  var METODE_LABEL = { tunai: "Tunai", qris: "QRIS", ewallet: "E-Wallet", transfer: "Transfer" };

  var listEl = document.getElementById("pesanan-list");
  var emptyEl = document.getElementById("pesanan-empty");
  var toast = document.getElementById("pos-toast");
  var shell = document.querySelector(".pos-shell");
  var csrfToken = shell ? shell.getAttribute("data-csrf") || "" : "";
  var toastTimer = null;
  var loading = false;
  var failed = false;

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

  // ---------- Kartu pesanan ----------
  function itemRow(item) {
    var row = el("li", "order-item");

    var main = el("div", "order-item__main");
    var name = el("span", "order-item__name");
    name.appendChild(el("strong", "", (item.qty || 0) + "× "));
    name.appendChild(document.createTextNode(item.nama || ""));
    main.appendChild(name);
    main.appendChild(el("span", "order-item__price", rupiah(item.subtotal)));

    row.appendChild(main);

    var notes = [];
    if (item.opsi && item.opsi.length) {
      notes.push(item.opsi.join(" · "));
    }
    if (item.catatan) {
      notes.push(item.catatan);
    }
    if (notes.length) {
      row.appendChild(el("p", "order-item__note", notes.join(" · ")));
    }
    return row;
  }

  function orderCard(order) {
    var card = el("article", "order-card");

    var head = el("div", "order-card__head");
    var title = el("div", "order-card__title");
    title.appendChild(el("span", "order-card__number", "#" + (order.nomor_label || "-")));
    title.appendChild(
      el("span", "adm-badge adm-badge--" + order.status, STATUS_LABEL[order.status] || order.status)
    );

    var metaParts = [jam(order.dibuat_pada), TIPE_LABEL[order.tipe] || order.tipe];
    if (order.nama_pelanggan) {
      metaParts.push(order.nama_pelanggan);
    }
    head.appendChild(title);
    head.appendChild(el("span", "order-card__meta", metaParts.join(" · ")));
    card.appendChild(head);

    var items = el("ul", "order-card__items");
    var lines = order.items || [];
    if (lines.length) {
      lines.forEach(function (item) {
        items.appendChild(itemRow(item));
      });
    } else {
      items.appendChild(el("li", "order-item", "Tidak ada item."));
    }
    card.appendChild(items);

    var foot = el("div", "order-card__foot");
    var pay = el("span", "order-card__pay", METODE_LABEL[order.metode] || order.metode || "-");
    foot.appendChild(pay);

    var kanan = el("div", "order-card__actions");
    kanan.appendChild(el("strong", "order-card__total", rupiah(order.total)));
    if (order.bisa_refund) {
      var refund = el("button", "order-card__refund", "Refund");
      refund.type = "button";
      refund.setAttribute("data-refund", String(order.order_id));
      kanan.appendChild(refund);
    }
    if (order.status === "siap") {
      var selesai = el("button", "order-card__done", "Selesaikan");
      selesai.type = "button";
      selesai.setAttribute("data-order", String(order.order_id));
      kanan.appendChild(selesai);
    }
    foot.appendChild(kanan);
    card.appendChild(foot);

    return card;
  }

  function render(data) {
    var orders = data.orders || [];
    var siap = 0;
    var proses = 0;

    listEl.innerHTML = "";
    orders.forEach(function (order) {
      if (order.status === "siap") {
        siap += 1;
      } else {
        proses += 1;
      }
      listEl.appendChild(orderCard(order));
    });

    setText("pesanan-aktif", numberFormat.format(orders.length));
    setText("pesanan-siap", numberFormat.format(siap));
    setText("pesanan-proses", numberFormat.format(proses));
    setText("pesanan-total", numberFormat.format(orders.length) + " aktif");

    if (emptyEl) {
      emptyEl.hidden = orders.length > 0;
    }
    setText("pesanan-updated", "diperbarui " + jam(new Date().toISOString()) + " WIB");
  }

  // ---------- Muat data ----------
  function load() {
    if (!listEl || loading) {
      return;
    }
    loading = true;

    fetch("/api/orders?scope=active", {
      credentials: "same-origin",
      cache: "no-store",
      headers: { Accept: "application/json" },
    })
      .then(function (response) {
        if (response.status === 401 || response.status === 403) {
          window.location.href = "/login?next=%2Fkasir%2Fpesanan";
          throw new Error("sesi berakhir");
        }
        if (!response.ok) {
          throw new Error("gagal memuat pesanan");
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
          showToast("Gagal memuat pesanan. Mencoba lagi…");
        }
        failed = true;
      })
      .finally(function () {
        loading = false;
      });
  }

  function finishOrder(orderID, button) {
    button.disabled = true;
    fetch("/api/orders/" + encodeURIComponent(orderID) + "/status", {
      method: "POST",
      credentials: "same-origin",
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
        "X-CSRF-Token": csrfToken,
      },
      body: "{}",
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
          showToast(result.body && result.body.error ? result.body.error : "Gagal menyelesaikan pesanan.");
          button.disabled = false;
          return;
        }
        showToast("Pesanan selesai.");
        load();
      })
      .catch(function () {
        showToast("Tidak bisa menghubungi server.");
        button.disabled = false;
      });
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

  if (listEl) {
    listEl.addEventListener("click", function (event) {
      var refund = event.target.closest("[data-refund]");
      if (refund) {
        refundOrder(refund.getAttribute("data-refund"), refund);
        return;
      }
      var button = event.target.closest("[data-order]");
      if (!button) {
        return;
      }
      finishOrder(button.getAttribute("data-order"), button);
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