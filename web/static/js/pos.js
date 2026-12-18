(function () {
  "use strict";

  // ---------- Jam live WIB ----------
  var timeFormatter = new Intl.DateTimeFormat("en-GB", {
    timeZone: "Asia/Jakarta",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });
  var dateFormatter = new Intl.DateTimeFormat("id-ID", {
    timeZone: "Asia/Jakarta",
    day: "numeric",
    month: "short",
    year: "numeric",
  });

  function clockText() {
    return timeFormatter.format(new Date()).replace(":", ".");
  }

  var clockEls = document.querySelectorAll("[data-clock]");
  function updateClock() {
    var text = clockText() + " WIB";
    clockEls.forEach(function (el) {
      el.textContent = text;
    });
  }
  if (clockEls.length) {
    updateClock();
    setInterval(updateClock, 10000);
  }

  var stampEl = document.querySelector("[data-receipt-stamp]");
  if (stampEl) {
    stampEl.textContent = dateFormatter.format(new Date()) + " · " + clockText() + " WIB";
  }

  // ---------- Data menu dari server ----------
  var menuData = { categories: [], items: [], tables: [] };
  var menuEl = document.getElementById("pos-menu");
  if (menuEl) {
    try {
      menuData = JSON.parse(menuEl.textContent || "{}");
    } catch (err) {
      menuData = { categories: [], items: [], tables: [] };
    }
  }

  var menuById = {};
  (menuData.items || []).forEach(function (item) {
    menuById[String(item.id)] = item;
  });

  var shell = document.querySelector(".pos-shell");
  var csrfToken = shell ? shell.getAttribute("data-csrf") || "" : "";

  function formatRupiah(value) {
    return "Rp" + new Intl.NumberFormat("id-ID").format(value);
  }

  function padNumber(value) {
    return String(value).padStart(3, "0");
  }

  // ---------- Filter menu ----------
  var grid = document.getElementById("menu-grid");
  if (!grid) {
    return;
  }

  var cards = Array.prototype.slice.call(grid.querySelectorAll("[data-menu-card]"));
  var searchInput = document.getElementById("menu-search");
  var emptyMsg = document.getElementById("menu-empty");
  var activeCat = "Semua";

  function applyFilter() {
    var query = searchInput ? searchInput.value.trim().toLowerCase() : "";
    var visible = 0;

    cards.forEach(function (card) {
      var matchCat = activeCat === "Semua" || card.getAttribute("data-kategori") === activeCat;
      var matchQuery = !query || card.textContent.toLowerCase().indexOf(query) !== -1;
      var show = matchCat && matchQuery;
      card.hidden = !show;
      if (show) {
        visible += 1;
      }
    });

    if (emptyMsg) {
      emptyMsg.hidden = visible > 0;
    }
  }

  document.querySelectorAll("[data-cat-tab]").forEach(function (tab) {
    tab.addEventListener("click", function () {
      activeCat = tab.getAttribute("data-cat-tab");
      document.querySelectorAll("[data-cat-tab]").forEach(function (other) {
        var active = other === tab;
        other.classList.toggle("is-active", active);
        other.setAttribute("aria-selected", active ? "true" : "false");
      });
      applyFilter();
    });
  });

  if (searchInput) {
    searchInput.addEventListener("input", applyFilter);
  }

  // ---------- Keranjang ----------
  var cart = new Map();
  var receiptItems = document.getElementById("receipt-items");
  var receiptCount = document.getElementById("receipt-count");
  var receiptTotal = document.getElementById("receipt-total");
  var cartTotal = document.getElementById("cart-total");
  var receiptNumberEl = document.getElementById("receipt-number");
  var sendButton = document.getElementById("send-order");
  var customerInput = document.getElementById("customer-name");
  var cashField = document.getElementById("cash-field");
  var cashInput = document.getElementById("cash-received");
  var cashChange = document.getElementById("cash-change");
  var toast = document.getElementById("pos-toast");
  var toastTimer = null;
  var sending = false;

  function totals() {
    var qty = 0;
    var sum = 0;
    cart.forEach(function (line) {
      qty += line.qty;
      sum += line.unitHarga * line.qty;
    });
    return { qty: qty, sum: sum };
  }

  function updateCash() {
    if (!cashInput || !cashChange) {
      return;
    }
    var total = totals().sum;
    var diterima = Number(cashInput.value) || 0;
    var kembalian = diterima - total;
    cashChange.textContent = "Kembalian " + formatRupiah(kembalian > 0 ? kembalian : 0);
    cashChange.classList.toggle("is-negative", total > 0 && kembalian < 0);
  }

  function render() {
    if (!receiptItems) {
      return;
    }

    receiptItems.innerHTML = "";
    if (cart.size === 0) {
      var empty = document.createElement("div");
      empty.className = "receipt__row receipt__row--empty";
      empty.textContent = "Belum ada item. Pilih menu di sebelah kiri.";
      receiptItems.appendChild(empty);
    } else {
      cart.forEach(function (line) {
        var row = document.createElement("div");
        row.className = "receipt__row";
        row.title = "Klik untuk kurangi satu";

        var name = document.createElement("span");
        name.className = "r-name";
        name.textContent = line.nama;
        if (line.options.length) {
          var opt = document.createElement("small");
          opt.className = "r-opt";
          opt.textContent = line.options
            .map(function (o) {
              return o.nama;
            })
            .join(", ");
          name.appendChild(opt);
        }

        var qty = document.createElement("span");
        qty.className = "r-qty";
        qty.textContent = "×" + line.qty;

        var price = document.createElement("span");
        price.className = "r-price";
        price.textContent = formatRupiah(line.unitHarga * line.qty);

        row.appendChild(name);
        row.appendChild(qty);
        row.appendChild(price);
        row.addEventListener("click", function () {
          decrement(line.key);
        });
        receiptItems.appendChild(row);
      });
    }

    var t = totals();
    var label = formatRupiah(t.sum);
    if (receiptCount) {
      receiptCount.textContent = t.qty;
    }
    if (receiptTotal) {
      receiptTotal.textContent = label;
    }
    if (cartTotal) {
      cartTotal.textContent = label;
    }
    if (sendButton) {
      sendButton.disabled = sending || t.qty === 0;
    }
    updateCash();
  }

  function lineKey(itemID, options) {
    var ids = options
      .map(function (o) {
        return o.id;
      })
      .sort(function (a, b) {
        return a - b;
      });
    return itemID + "|" + ids.join(",");
  }

  function addLine(item, options) {
    var key = lineKey(item.id, options);
    var existing = cart.get(key);
    if (existing) {
      existing.qty += 1;
    } else {
      var tambahan = options.reduce(function (sum, o) {
        return sum + (o.tambahan || 0);
      }, 0);
      cart.set(key, {
        key: key,
        id: String(item.id),
        nama: item.nama,
        unitHarga: Number(item.harga) + tambahan,
        options: options,
        qty: 1,
      });
    }
    render();
  }

  function decrement(key) {
    var line = cart.get(key);
    if (!line) {
      return;
    }
    line.qty -= 1;
    if (line.qty <= 0) {
      cart.delete(key);
    }
    render();
  }

  function addFromCard(card) {
    var id = card.getAttribute("data-id");
    var item = menuById[id];
    if (!item) {
      item = {
        id: Number(id),
        nama: card.getAttribute("data-nama"),
        harga: Number(card.getAttribute("data-harga")),
        groups: [],
      };
    }
    if (item.groups && item.groups.length) {
      openOptions(item);
    } else {
      addLine(item, []);
    }
  }

  // ---------- Modal opsi ----------
  function openOptions(item) {
    var overlay = document.createElement("div");
    overlay.className = "opt-overlay";

    var dialog = document.createElement("div");
    dialog.className = "opt-dialog";
    dialog.setAttribute("role", "dialog");
    dialog.setAttribute("aria-modal", "true");
    dialog.setAttribute("aria-label", "Opsi " + item.nama);

    var head = document.createElement("div");
    head.className = "opt-head";
    var title = document.createElement("h2");
    title.className = "opt-title";
    title.textContent = item.nama;
    var subtitle = document.createElement("p");
    subtitle.className = "opt-subtitle";
    subtitle.textContent = formatRupiah(item.harga) + " · pilih opsi penyajian";
    head.appendChild(title);
    head.appendChild(subtitle);
    dialog.appendChild(head);

    var body = document.createElement("div");
    body.className = "opt-body";
    dialog.appendChild(body);

    var groups = [];
    item.groups.forEach(function (group) {
      var fieldset = document.createElement("fieldset");
      fieldset.className = "opt-group";

      var legend = document.createElement("legend");
      legend.className = "opt-legend";
      legend.textContent = group.nama + (group.wajib ? " · wajib" : " · opsional");
      fieldset.appendChild(legend);

      var choices = [];
      if (!group.wajib) {
        choices.push({ id: 0, nama: "Tanpa " + group.nama, tambahan: 0 });
      }
      group.options.forEach(function (option) {
        choices.push(option);
      });

      var groupName = "opt-" + item.id + "-" + group.id;
      choices.forEach(function (choice) {
        var label = document.createElement("label");
        label.className = "opt-choice";

        var radio = document.createElement("input");
        radio.type = "radio";
        radio.name = groupName;
        radio.value = String(choice.id);
        if (choice.id === 0) {
          radio.checked = true;
        }

        var text = document.createElement("span");
        text.className = "opt-choice__text";
        text.textContent = choice.nama;
        if (choice.tambahan > 0) {
          var extra = document.createElement("small");
          extra.className = "opt-choice__extra";
          extra.textContent = "+" + formatRupiah(choice.tambahan);
          text.appendChild(extra);
        }

        label.appendChild(radio);
        label.appendChild(text);
        fieldset.appendChild(label);
      });

      body.appendChild(fieldset);
      groups.push({ group: group, name: groupName });
    });

    var totalEl = document.createElement("div");
    totalEl.className = "opt-total";
    totalEl.textContent = formatRupiah(item.harga);
    dialog.appendChild(totalEl);

    var foot = document.createElement("div");
    foot.className = "opt-foot";
    var cancel = document.createElement("button");
    cancel.type = "button";
    cancel.className = "opt-btn opt-btn--ghost";
    cancel.textContent = "Batal";
    var confirm = document.createElement("button");
    confirm.type = "button";
    confirm.className = "opt-btn opt-btn--primary";
    confirm.textContent = "Tambahkan";
    foot.appendChild(cancel);
    foot.appendChild(confirm);
    dialog.appendChild(foot);

    function close() {
      overlay.remove();
    }

    function selectedOptions() {
      var picked = [];
      for (var i = 0; i < groups.length; i += 1) {
        var entry = groups[i];
        var checked = dialog.querySelector('input[name="' + entry.name + '"]:checked');
        var id = checked ? Number(checked.value) : 0;
        if (entry.group.wajib && id === 0) {
          return { error: entry.group.nama };
        }
        if (id === 0) {
          continue;
        }
        var found = entry.group.options.find(function (option) {
          return option.id === id;
        });
        if (found) {
          picked.push(found);
        }
      }
      return { options: picked };
    }

    function refreshTotal() {
      var result = selectedOptions();
      var tambahan = (result.options || []).reduce(function (sum, o) {
        return sum + (o.tambahan || 0);
      }, 0);
      totalEl.textContent = formatRupiah(item.harga + tambahan);
    }

    dialog.addEventListener("change", refreshTotal);

    cancel.addEventListener("click", close);
    overlay.addEventListener("click", function (event) {
      if (event.target === overlay) {
        close();
      }
    });

    confirm.addEventListener("click", function () {
      var result = selectedOptions();
      if (result.error) {
        showToast("Pilih opsi " + result.error + " terlebih dahulu.");
        return;
      }
      addLine(item, result.options);
      close();
    });

    document.addEventListener("keydown", function onKey(event) {
      if (event.key === "Escape" && document.body.contains(overlay)) {
        document.removeEventListener("keydown", onKey);
        close();
      }
    });

    overlay.appendChild(dialog);
    document.body.appendChild(overlay);
  }

  // ---------- Tombol tambah pada kartu ----------
  cards.forEach(function (card) {
    var button = card.querySelector("[data-add]");
    if (button) {
      button.addEventListener("click", function () {
        addFromCard(card);
      });
    }
  });

  // ---------- Tipe pesanan ----------
  var orderType = "dine_in";
  var typeOptions = Array.prototype.slice.call(document.querySelectorAll("[data-tipe]"));
  var receiptTypeEl = document.getElementById("receipt-type");

  function setOrderType(value) {
    orderType = value === "take_away" ? "take_away" : "dine_in";
    typeOptions.forEach(function (option) {
      var active = option.getAttribute("data-tipe") === orderType;
      option.classList.toggle("is-active", active);
      option.setAttribute("aria-pressed", active ? "true" : "false");
    });
    if (receiptTypeEl) {
      receiptTypeEl.textContent = orderType === "take_away" ? "Bawa pulang" : "Makan di tempat";
    }
  }

  typeOptions.forEach(function (option) {
    option.addEventListener("click", function () {
      setOrderType(option.getAttribute("data-tipe"));
    });
  });
  setOrderType("dine_in");

  // ---------- Metode pembayaran ----------
  var method = "tunai";
  document.querySelectorAll("[data-pay]").forEach(function (option) {
    option.addEventListener("click", function () {
      method = option.getAttribute("data-pay");
      document.querySelectorAll("[data-pay]").forEach(function (other) {
        other.classList.toggle("is-active", other === option);
      });
      if (cashField) {
        cashField.hidden = method !== "tunai";
      }
    });
  });

  if (cashInput) {
    cashInput.addEventListener("input", updateCash);
  }

  // ---------- Toast ----------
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
    }, 3600);
  }

  // ---------- Kirim pesanan ke server ----------
  if (sendButton) {
    sendButton.addEventListener("click", function () {
      var t = totals();
      if (t.qty === 0) {
        showToast("Pilih menu terlebih dahulu.");
        return;
      }

      var diterima = t.sum;
      if (method === "tunai") {
        diterima = cashInput ? Number(cashInput.value) || 0 : 0;
        if (diterima < t.sum) {
          showToast("Uang diterima kurang dari total.");
          if (cashInput) {
            cashInput.focus();
          }
          return;
        }
      }

      var payload = {
        tipe: orderType,
        nama_pelanggan: customerInput ? customerInput.value.trim() : "",
        catatan: "",
        metode: method,
        diterima: diterima,
        referensi: "",
        items: [],
      };
      cart.forEach(function (line) {
        payload.items.push({
          menu_item_id: Number(line.id),
          qty: line.qty,
          catatan: "",
          option_ids: line.options.map(function (o) {
            return o.id;
          }),
        });
      });

      sending = true;
      render();

      fetch("/api/orders", {
        method: "POST",
        credentials: "same-origin",
        headers: {
          "Content-Type": "application/json",
          Accept: "application/json",
          "X-CSRF-Token": csrfToken,
        },
        body: JSON.stringify(payload),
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
            showToast(result.body && result.body.error ? result.body.error : "Gagal mengirim pesanan.");
            return;
          }

          var pesan = "Pesanan #" + result.body.nomor_label + " terkirim ke barista";
          if (method === "tunai") {
            pesan += " · kembalian " + formatRupiah(result.body.kembalian || 0);
          }
          if (payload.nama_pelanggan) {
            pesan += " untuk " + payload.nama_pelanggan;
          }
          showToast(pesan + ".");

          if (receiptNumberEl) {
            receiptNumberEl.textContent = "#KSR-" + padNumber((result.body.nomor_urut || 0) + 1);
          }
          cart.clear();
          setOrderType("dine_in");
          if (customerInput) {
            customerInput.value = "";
          }
          if (cashInput) {
            cashInput.value = "";
          }
        })
        .catch(function () {
          showToast("Tidak bisa menghubungi server.");
        })
        .finally(function () {
          sending = false;
          render();
        });
    });
  }

  render();
})();
