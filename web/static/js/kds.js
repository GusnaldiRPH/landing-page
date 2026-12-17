(function () {
  "use strict";

  var body = document.querySelector(".kds-body");
  var station = body ? body.getAttribute("data-station") || "bar" : "bar";
  var csrfToken = body ? body.getAttribute("data-csrf") || "" : "";

  var board = document.getElementById("kds-board");
  var emptyEl = document.getElementById("kds-empty");
  var toast = document.getElementById("kds-toast");
  var toastTimer = null;
  var loading = false;

  var timeFormatter = new Intl.DateTimeFormat("en-GB", {
    timeZone: "Asia/Jakarta",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });

  var clockEls = document.querySelectorAll("[data-clock]");
  function updateClock() {
    var text = timeFormatter.format(new Date()).replace(":", ".") + " WIB";
    clockEls.forEach(function (el) {
      el.textContent = text;
    });
  }
  if (clockEls.length) {
    updateClock();
    setInterval(updateClock, 10000);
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

  function jam(iso) {
    if (!iso) {
      return "--.--";
    }
    var date = new Date(iso);
    if (isNaN(date.getTime())) {
      return "--.--";
    }
    return timeFormatter.format(date).replace(":", ".");
  }

  function tipeLabel(tipe) {
    return tipe === "take_away" ? "Bawa pulang" : "Makan di tempat";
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

  function renderItem(item) {
    var row = el("div", "kds-item");

    var main = el("div", "kds-item__main");
    var name = el("div", "kds-item__name");
    name.appendChild(el("span", "kds-item__qty", item.qty + "×"));
    name.appendChild(el("span", "kds-item__title", item.nama));
    main.appendChild(name);

    if (item.opsi && item.opsi.length) {
      main.appendChild(el("p", "kds-item__opt", item.opsi.join(" · ")));
    }
    if (item.catatan) {
      main.appendChild(el("p", "kds-item__note", "Catatan: " + item.catatan));
    }

    var action;
    if (item.status === "diproses") {
      action = el("button", "kds-action kds-action--ready", "Siap");
      action.setAttribute("data-status", "siap");
    } else {
      action = el("button", "kds-action kds-action--start", "Proses");
      action.setAttribute("data-status", "diproses");
    }
    action.type = "button";
    action.setAttribute("data-item", String(item.id));

    row.appendChild(main);
    row.appendChild(action);
    return row;
  }

  function renderOrder(order) {
    var card = el("article", "kds-card");
    card.setAttribute("data-order", String(order.order_id));

    var head = el("header", "kds-card__head");
    var title = el("div", "kds-card__title");
    title.appendChild(el("span", "kds-card__number", "#" + order.nomor_label));
    title.appendChild(el("span", "kds-card__type", tipeLabel(order.tipe)));
    head.appendChild(title);

    var meta = el("div", "kds-card__meta");
    meta.appendChild(el("span", "kds-card__time", jam(order.dibuat_pada)));
    if (order.nama_pelanggan) {
      meta.appendChild(el("span", "kds-card__customer", order.nama_pelanggan));
    }
    head.appendChild(meta);
    card.appendChild(head);

    if (order.bisa_refund) {
      var bar = el("div", "kds-card__refund-bar");
      var refund = el("button", "kds-refund", "Refund pesanan");
      refund.type = "button";
      refund.setAttribute("data-refund", String(order.order_id));
      bar.appendChild(refund);
      card.appendChild(bar);
    }

    var list = el("div", "kds-card__items");
    (order.items || []).forEach(function (item) {
      list.appendChild(renderItem(item));
    });
    card.appendChild(list);

    return card;
  }

  function render(orders) {
    if (!board) {
      return;
    }
    board.innerHTML = "";
    if (!orders.length) {
      if (emptyEl) {
        emptyEl.hidden = false;
      }
      return;
    }
    if (emptyEl) {
      emptyEl.hidden = true;
    }
    orders.forEach(function (order) {
      board.appendChild(renderOrder(order));
    });
  }

  function load() {
    if (loading) {
      return;
    }
    loading = true;
    fetch("/api/kds?station=" + encodeURIComponent(station), {
      credentials: "same-origin",
      headers: { Accept: "application/json" },
    })
      .then(function (response) {
        if (!response.ok) {
          throw new Error("gagal memuat antrean");
        }
        return response.json();
      })
      .then(function (payload) {
        render((payload && payload.orders) || []);
      })
      .catch(function () {
        showToast("Gagal memuat antrean.");
      })
      .finally(function () {
        loading = false;
      });
  }

  function updateStatus(itemID, status, button) {
    button.disabled = true;
    fetch("/api/kds/items/" + encodeURIComponent(itemID) + "/status", {
      method: "POST",
      credentials: "same-origin",
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
        "X-CSRF-Token": csrfToken,
      },
      body: JSON.stringify({ status: status }),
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
          showToast(result.body && result.body.error ? result.body.error : "Gagal memperbarui item.");
          button.disabled = false;
          return;
        }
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

  if (board) {
    board.addEventListener("click", function (event) {
      var refund = event.target.closest("[data-refund]");
      if (refund) {
        refundOrder(refund.getAttribute("data-refund"), refund);
        return;
      }
      var button = event.target.closest("[data-item]");
      if (!button) {
        return;
      }
      var itemID = button.getAttribute("data-item");
      var status = button.getAttribute("data-status");
      updateStatus(itemID, status, button);
    });
  }

  load();
  setInterval(load, 3500);
})();
