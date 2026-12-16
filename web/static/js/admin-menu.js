(function () {
  "use strict";

  var K = window.KedaiAdmin;
  if (!K) {
    return;
  }

  var state = { categories: [], items: [] };
  var rowsBody = document.getElementById("adm-menu-rows");
  var countEl = document.getElementById("adm-menu-count");
  var updatedEl = document.getElementById("adm-menu-updated");
  var searchInput = document.getElementById("adm-menu-search");
  var catFilter = document.getElementById("adm-menu-filter-kategori");
  var statusFilter = document.getElementById("adm-menu-filter-status");
  var modal = document.getElementById("adm-menu-modal");
  var form = document.getElementById("adm-menu-form");
  var gambarInput = document.getElementById("adm-menu-gambar");
  var gambarPreviewWrap = document.getElementById("adm-menu-gambar-preview-wrap");
  var gambarPreview = document.getElementById("adm-menu-gambar-preview");
  var gambarHapus = document.getElementById("adm-menu-gambar-hapus");

  var MAKS_SISI = 1200;
  var KUALITAS = 0.85;
  var MAKS_BYTES = 2 * 1024 * 1024;

  // ---------- Kompres foto sebelum unggah ----------
  function kompresGambar(file) {
    return new Promise(function (resolve, reject) {
      if (!file) {
        resolve(null);
        return;
      }
      var url = URL.createObjectURL(file);
      var img = new Image();
      img.onload = function () {
        var skala = Math.min(1, MAKS_SISI / Math.max(img.width, img.height));
        var w = Math.round(img.width * skala);
        var h = Math.round(img.height * skala);
        var canvas = document.createElement("canvas");
        canvas.width = w;
        canvas.height = h;
        var ctx = canvas.getContext("2d");
        ctx.fillStyle = "#fff";
        ctx.fillRect(0, 0, w, h);
        ctx.drawImage(img, 0, 0, w, h);
        URL.revokeObjectURL(url);
        canvas.toBlob(
          function (blob) {
            if (!blob) {
              reject(new Error("Gagal mengompres gambar."));
              return;
            }
            if (blob.size > MAKS_BYTES) {
              reject(new Error("Gambar masih lebih dari 2 MB setelah dikompres."));
              return;
            }
            resolve(blob);
          },
          "image/jpeg",
          KUALITAS
        );
      };
      img.onerror = function () {
        URL.revokeObjectURL(url);
        reject(new Error("Berkas bukan gambar yang valid."));
      };
      img.src = url;
    });
  }

  function tampilkanPreview(src) {
    if (!gambarPreviewWrap || !gambarPreview) {
      return;
    }
    if (src) {
      gambarPreview.src = src;
      gambarPreviewWrap.hidden = false;
    } else {
      gambarPreview.removeAttribute("src");
      gambarPreviewWrap.hidden = true;
    }
  }

  function fillSelect(select, categories, placeholder) {
    if (!select) {
      return;
    }
    var current = select.value;
    select.innerHTML = "";
    if (placeholder) {
      select.appendChild(new Option(placeholder, ""));
    }
    categories.forEach(function (category) {
      select.appendChild(new Option(category.nama, String(category.id)));
    });
    if (current) {
      select.value = current;
    }
  }

  function renderFilters() {
    fillSelect(catFilter, state.categories, "Semua kategori");
    fillSelect(document.getElementById("adm-menu-kategori"), state.categories, "");
  }

  function filteredItems() {
    var query = searchInput ? searchInput.value.trim().toLowerCase() : "";
    var category = catFilter ? catFilter.value : "";
    var status = statusFilter ? statusFilter.value : "";

    return state.items.filter(function (item) {
      if (query) {
        var haystack = (item.nama + " " + (item.deskripsi || "")).toLowerCase();
        if (haystack.indexOf(query) === -1) {
          return false;
        }
      }
      if (category && String(item.kategori_id) !== category) {
        return false;
      }
      switch (status) {
        case "tersedia":
          return item.tersedia;
        case "habis":
          return !item.tersedia;
        case "aktif":
          return item.aktif;
        case "nonaktif":
          return !item.aktif;
        default:
          return true;
      }
    });
  }

  function actionButton(label, action, id, variant) {
    var button = K.el("button", "adm-btn adm-btn--small " + (variant || "adm-btn--ghost"), label);
    button.type = "button";
    button.setAttribute("data-action", action);
    button.setAttribute("data-id", String(id));
    return button;
  }

  function renderItems() {
    if (!rowsBody) {
      return;
    }
    var items = filteredItems();
    rowsBody.innerHTML = "";

    if (countEl) {
      countEl.textContent = K.angka(items.length) + " dari " + K.angka(state.items.length) + " menu";
    }

    if (!items.length) {
      var emptyRow = K.el("tr");
      var emptyCell = K.el("td", "adm-empty", "Belum ada menu yang cocok.");
      emptyCell.colSpan = 6;
      emptyRow.appendChild(emptyCell);
      rowsBody.appendChild(emptyRow);
      return;
    }

    items.forEach(function (item) {
      var tr = K.el("tr");

      var nameCell = K.el("td");
      var nameWrap = K.el("div", "adm-item");
      nameWrap.appendChild(K.el("strong", "adm-item__name", item.nama));
      if (item.deskripsi) {
        nameWrap.appendChild(K.el("span", "adm-item__desc", item.deskripsi));
      }
      nameCell.appendChild(nameWrap);
      tr.appendChild(nameCell);

      tr.appendChild(K.el("td", "", item.kategori || "-"));
      tr.appendChild(K.el("td", "is-num", K.rupiah(item.harga)));
      tr.appendChild(K.el("td", "", K.STATION_LABEL[item.station] || item.station));

      var statusCell = K.el("td");
      var badges = K.el("div", "adm-badges");
      badges.appendChild(
        K.el("span", "adm-badge " + (item.tersedia ? "adm-badge--ok" : "adm-badge--off"), item.tersedia ? "Tersedia" : "Habis")
      );
      badges.appendChild(
        K.el("span", "adm-badge " + (item.aktif ? "adm-badge--ok" : "adm-badge--off"), item.aktif ? "Aktif" : "Nonaktif")
      );
      statusCell.appendChild(badges);
      tr.appendChild(statusCell);

      var actionCell = K.el("td");
      var actions = K.el("div", "adm-actions");
      actions.appendChild(actionButton("Edit", "edit", item.id));
      actions.appendChild(
        actionButton(item.tersedia ? "Habiskan" : "Tersedia", "toggle-tersedia", item.id, "adm-btn--ghost")
      );
      actions.appendChild(
        actionButton(item.aktif ? "Nonaktifkan" : "Aktifkan", "toggle-aktif", item.id, "adm-btn--ghost")
      );
      actionCell.appendChild(actions);
      tr.appendChild(actionCell);

      rowsBody.appendChild(tr);
    });
  }

  function renderCategories() {
    var list = document.getElementById("adm-cat-list");
    var count = document.getElementById("adm-cat-count");
    if (count) {
      count.textContent = K.angka(state.categories.length) + " kategori";
    }
    if (!list) {
      return;
    }
    list.innerHTML = "";

    if (!state.categories.length) {
      list.appendChild(K.el("p", "adm-empty", "Belum ada kategori."));
      return;
    }

    state.categories.forEach(function (category) {
      var row = K.el("div", "adm-cat-row");
      row.setAttribute("data-id", String(category.id));

      var nama = K.el("input", "adm-input");
      nama.type = "text";
      nama.maxLength = 60;
      nama.value = category.nama;
      nama.setAttribute("aria-label", "Nama kategori");
      nama.setAttribute("data-field", "nama");

      var urutan = K.el("input", "adm-input adm-input--num");
      urutan.type = "number";
      urutan.min = "0";
      urutan.max = "9999";
      urutan.value = String(category.urutan);
      urutan.setAttribute("aria-label", "Urutan kategori");
      urutan.setAttribute("data-field", "urutan");

      var save = K.el("button", "adm-btn adm-btn--small", "Simpan");
      save.type = "button";
      save.setAttribute("data-action", "save-category");

      var remove = K.el("button", "adm-btn adm-btn--small adm-btn--danger", "Hapus");
      remove.type = "button";
      remove.setAttribute("data-action", "delete-category");

      row.appendChild(nama);
      row.appendChild(urutan);
      row.appendChild(save);
      row.appendChild(remove);
      list.appendChild(row);
    });
  }

  function render() {
    renderFilters();
    renderItems();
    renderCategories();
  }

  function load() {
    return K.request("/api/admin/menu")
      .then(function (data) {
        state.categories = data.categories || [];
        state.items = data.items || [];
        render();
        if (updatedEl) {
          updatedEl.textContent = "diperbarui " + K.jam(new Date().toISOString()) + " WIB";
        }
      })
      .catch(function (err) {
        if (err.message !== "sesi berakhir") {
          K.toast(err.message || "Gagal memuat menu.");
        }
      });
  }

  function openMenuModal(item) {
    if (!modal) {
      return;
    }
    var title = document.getElementById("adm-menu-modal-title");
    var submit = document.getElementById("adm-menu-submit");
    var idInput = document.getElementById("adm-menu-id");
    var kategori = document.getElementById("adm-menu-kategori");

    fillSelect(kategori, state.categories, "");
    if (title) {
      title.textContent = item ? "Ubah menu" : "Tambah menu";
    }
    if (submit) {
      submit.textContent = item ? "Simpan perubahan" : "Simpan menu";
    }
    if (idInput) {
      idInput.value = item ? String(item.id) : "";
    }

    document.getElementById("adm-menu-nama").value = item ? item.nama : "";
    document.getElementById("adm-menu-kategori").value = item ? String(item.kategori_id) : "";
    document.getElementById("adm-menu-station").value = item ? item.station : "bar";
    document.getElementById("adm-menu-harga").value = item ? item.harga : "";
    document.getElementById("adm-menu-deskripsi").value = item ? item.deskripsi || "" : "";
    document.getElementById("adm-menu-tersedia").checked = item ? !!item.tersedia : true;
    document.getElementById("adm-menu-aktif").checked = item ? !!item.aktif : true;

    if (gambarInput) {
      gambarInput.value = "";
    }
    tampilkanPreview(item && item.gambar ? item.gambar : "");

    K.openModal("adm-menu-modal");
  }

  function findItem(id) {
    for (var i = 0; i < state.items.length; i++) {
      if (String(state.items[i].id) === String(id)) {
        return state.items[i];
      }
    }
    return null;
  }

  if (form) {
    form.addEventListener("submit", function (event) {
      event.preventDefault();
      var id = document.getElementById("adm-menu-id").value;
      var body = {
        nama: document.getElementById("adm-menu-nama").value.trim(),
        kategori_id: Number(document.getElementById("adm-menu-kategori").value),
        station: document.getElementById("adm-menu-station").value,
        harga: Number(document.getElementById("adm-menu-harga").value),
        deskripsi: document.getElementById("adm-menu-deskripsi").value.trim(),
        tersedia: document.getElementById("adm-menu-tersedia").checked,
        aktif: document.getElementById("adm-menu-aktif").checked,
      };

      var file = gambarInput && gambarInput.files ? gambarInput.files[0] : null;
      var submit = document.getElementById("adm-menu-submit");
      if (submit) {
        submit.disabled = true;
      }

      var path = id ? "/api/admin/menu/" + id : "/api/admin/menu";
      var method = id ? "PATCH" : "POST";
      var menuId = id;

      K.request(path, { method: method, body: body })
        .then(function (saved) {
          if (saved && saved.id) {
            menuId = String(saved.id);
          }
          if (!file || !menuId) {
            return null;
          }
          return kompresGambar(file).then(function (blob) {
            var fd = new FormData();
            fd.append("gambar", blob, "menu.jpg");
            return K.upload("/api/admin/menu/" + menuId + "/image", fd);
          });
        })
        .then(function () {
          K.closeModal("adm-menu-modal");
          K.toast(id ? "Menu diperbarui." : "Menu ditambahkan.");
          return load();
        })
        .catch(function (err) {
          if (err.message !== "sesi berakhir") {
            K.toast(err.message || "Gagal menyimpan menu.");
          }
        })
        .finally(function () {
          if (submit) {
            submit.disabled = false;
          }
        });
    });
  }

  if (gambarInput) {
    gambarInput.addEventListener("change", function () {
      var file = gambarInput.files ? gambarInput.files[0] : null;
      if (!file) {
        return;
      }
      tampilkanPreview(URL.createObjectURL(file));
    });
  }

  if (gambarHapus) {
    gambarHapus.addEventListener("click", function () {
      var id = document.getElementById("adm-menu-id").value;
      if (!id) {
        if (gambarInput) {
          gambarInput.value = "";
        }
        tampilkanPreview("");
        return;
      }
      if (!window.confirm("Hapus foto menu ini?")) {
        return;
      }
      gambarHapus.disabled = true;
      K.request("/api/admin/menu/" + id + "/image", { method: "DELETE" })
        .then(function () {
          K.toast("Foto menu dihapus.");
          return load();
        })
        .catch(function (err) {
          if (err.message !== "sesi berakhir") {
            K.toast(err.message || "Gagal menghapus foto.");
          }
        })
        .finally(function () {
          gambarHapus.disabled = false;
        });
    });
  }

  if (rowsBody) {
    rowsBody.addEventListener("click", function (event) {
      var button = event.target.closest("[data-action]");
      if (!button) {
        return;
      }
      var item = findItem(button.getAttribute("data-id"));
      if (!item) {
        return;
      }
      var action = button.getAttribute("data-action");

      if (action === "edit") {
        openMenuModal(item);
        return;
      }

      var body = {};
      if (action === "toggle-tersedia") {
        body.tersedia = !item.tersedia;
      } else if (action === "toggle-aktif") {
        body.aktif = !item.aktif;
      } else {
        return;
      }

      button.disabled = true;
      K.request("/api/admin/menu/" + item.id + "/status", { method: "POST", body: body })
        .then(function () {
          K.toast("Status menu diperbarui.");
          return load();
        })
        .catch(function (err) {
          if (err.message !== "sesi berakhir") {
            K.toast(err.message || "Gagal mengubah status.");
          }
        })
        .finally(function () {
          button.disabled = false;
        });
    });
  }

  ["adm-menu-search", "adm-menu-filter-kategori", "adm-menu-filter-status"].forEach(function (id) {
    var node = document.getElementById(id);
    if (node) {
      node.addEventListener("input", renderItems);
      node.addEventListener("change", renderItems);
    }
  });

  var addButton = document.getElementById("adm-menu-add");
  if (addButton) {
    addButton.addEventListener("click", function () {
      openMenuModal(null);
    });
  }

  var catForm = document.getElementById("adm-cat-form");
  if (catForm) {
    catForm.addEventListener("submit", function (event) {
      event.preventDefault();
      var body = {
        nama: document.getElementById("adm-cat-nama").value.trim(),
        urutan: Number(document.getElementById("adm-cat-urutan").value),
      };
      K.request("/api/admin/categories", { method: "POST", body: body })
        .then(function () {
          catForm.reset();
          document.getElementById("adm-cat-urutan").value = "0";
          K.toast("Kategori ditambahkan.");
          return load();
        })
        .catch(function (err) {
          if (err.message !== "sesi berakhir") {
            K.toast(err.message || "Gagal menambah kategori.");
          }
        });
    });
  }

  var catList = document.getElementById("adm-cat-list");
  if (catList) {
    catList.addEventListener("click", function (event) {
      var button = event.target.closest("[data-action]");
      if (!button) {
        return;
      }
      var row = button.closest(".adm-cat-row");
      if (!row) {
        return;
      }
      var id = row.getAttribute("data-id");
      var action = button.getAttribute("data-action");

      if (action === "save-category") {
        var body = {
          nama: row.querySelector('[data-field="nama"]').value.trim(),
          urutan: Number(row.querySelector('[data-field="urutan"]').value),
        };
        button.disabled = true;
        K.request("/api/admin/categories/" + id, { method: "PATCH", body: body })
          .then(function () {
            K.toast("Kategori diperbarui.");
            return load();
          })
          .catch(function (err) {
            if (err.message !== "sesi berakhir") {
              K.toast(err.message || "Gagal mengubah kategori.");
            }
          })
          .finally(function () {
            button.disabled = false;
          });
        return;
      }

      if (action === "delete-category") {
        if (!window.confirm("Hapus kategori ini? Menu di dalamnya harus dipindahkan dulu.")) {
          return;
        }
        button.disabled = true;
        K.request("/api/admin/categories/" + id, { method: "DELETE" })
          .then(function () {
            K.toast("Kategori dihapus.");
            return load();
          })
          .catch(function (err) {
            if (err.message !== "sesi berakhir") {
              K.toast(err.message || "Gagal menghapus kategori.");
            }
          })
          .finally(function () {
            button.disabled = false;
          });
      }
    });
  }

  load();
})();
