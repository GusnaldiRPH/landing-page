(function () {
  "use strict";

  var K = window.KedaiAdmin;
  if (!K) {
    return;
  }

  var state = { users: [] };
  var rowsBody = document.getElementById("adm-staf-rows");
  var countEl = document.getElementById("adm-staf-count");
  var updatedEl = document.getElementById("adm-staf-updated");
  var searchInput = document.getElementById("adm-staf-search");
  var roleFilter = document.getElementById("adm-staf-filter");
  var form = document.getElementById("adm-staf-form");
  var pinForm = document.getElementById("adm-pin-form");

  function filteredUsers() {
    var query = searchInput ? searchInput.value.trim().toLowerCase() : "";
    var role = roleFilter ? roleFilter.value : "";
    return state.users.filter(function (user) {
      if (role && user.role !== role) {
        return false;
      }
      if (query) {
        var haystack = (user.nama + " " + user.username).toLowerCase();
        if (haystack.indexOf(query) === -1) {
          return false;
        }
      }
      return true;
    });
  }

  function render() {
    if (!rowsBody) {
      return;
    }
    var users = filteredUsers();
    rowsBody.innerHTML = "";

    if (countEl) {
      countEl.textContent = K.angka(users.length) + " dari " + K.angka(state.users.length) + " staf";
    }

    if (!users.length) {
      var emptyRow = K.el("tr");
      var emptyCell = K.el("td", "adm-empty", "Belum ada staf yang cocok.");
      emptyCell.colSpan = 5;
      emptyRow.appendChild(emptyCell);
      rowsBody.appendChild(emptyRow);
      return;
    }

    users.forEach(function (user) {
      var tr = K.el("tr");

      var nameCell = K.el("td");
      var nameWrap = K.el("div", "adm-item");
      nameWrap.appendChild(K.el("strong", "adm-item__name", user.nama));
      nameCell.appendChild(nameWrap);
      tr.appendChild(nameCell);

      tr.appendChild(K.el("td", "", "@" + user.username));

      var roleCell = K.el("td");
      roleCell.appendChild(
        K.el("span", "adm-badge adm-badge--role-" + user.role, K.ROLE_LABEL[user.role] || user.role)
      );
      tr.appendChild(roleCell);

      var statusCell = K.el("td");
      statusCell.appendChild(
        K.el("span", "adm-badge " + (user.aktif ? "adm-badge--ok" : "adm-badge--off"), user.aktif ? "Aktif" : "Nonaktif")
      );
      tr.appendChild(statusCell);

      var actionCell = K.el("td");
      var actions = K.el("div", "adm-actions");

      var edit = K.el("button", "adm-btn adm-btn--small adm-btn--ghost", "Edit");
      edit.type = "button";
      edit.setAttribute("data-action", "edit");
      edit.setAttribute("data-id", String(user.id));
      actions.appendChild(edit);

      var pin = K.el("button", "adm-btn adm-btn--small adm-btn--ghost", "Reset PIN");
      pin.type = "button";
      pin.setAttribute("data-action", "reset-pin");
      pin.setAttribute("data-id", String(user.id));
      actions.appendChild(pin);

      actionCell.appendChild(actions);
      tr.appendChild(actionCell);

      rowsBody.appendChild(tr);
    });
  }

  function load() {
    return K.request("/api/admin/users")
      .then(function (data) {
        state.users = data.users || [];
        render();
        if (updatedEl) {
          updatedEl.textContent = "diperbarui " + K.jam(new Date().toISOString()) + " WIB";
        }
      })
      .catch(function (err) {
        if (err.message !== "sesi berakhir") {
          K.toast(err.message || "Gagal memuat staf.");
        }
      });
  }

  function findUser(id) {
    for (var i = 0; i < state.users.length; i++) {
      if (String(state.users[i].id) === String(id)) {
        return state.users[i];
      }
    }
    return null;
  }

  function openStaffModal(user) {
    var title = document.getElementById("adm-staf-modal-title");
    var submit = document.getElementById("adm-staf-submit");
    var pinField = document.getElementById("adm-staf-pin-field");
    var pinInput = document.getElementById("adm-staf-pin");

    if (title) {
      title.textContent = user ? "Ubah staf" : "Tambah staf";
    }
    if (submit) {
      submit.textContent = user ? "Simpan perubahan" : "Simpan staf";
    }
    if (pinField) {
      pinField.hidden = !!user;
    }
    if (pinInput) {
      pinInput.value = "";
      pinInput.required = !user;
    }

    document.getElementById("adm-staf-id").value = user ? String(user.id) : "";
    document.getElementById("adm-staf-nama").value = user ? user.nama : "";
    document.getElementById("adm-staf-username").value = user ? user.username : "";
    document.getElementById("adm-staf-role").value = user ? user.role : "kasir";
    document.getElementById("adm-staf-aktif").checked = user ? !!user.aktif : true;

    K.openModal("adm-staf-modal");
  }

  if (form) {
    form.addEventListener("submit", function (event) {
      event.preventDefault();
      var id = document.getElementById("adm-staf-id").value;
      var body = {
        nama: document.getElementById("adm-staf-nama").value.trim(),
        username: document.getElementById("adm-staf-username").value.trim().toLowerCase(),
        role: document.getElementById("adm-staf-role").value,
        aktif: document.getElementById("adm-staf-aktif").checked,
      };
      if (!id) {
        body.pin = document.getElementById("adm-staf-pin").value.trim();
      }

      var submit = document.getElementById("adm-staf-submit");
      if (submit) {
        submit.disabled = true;
      }

      var path = id ? "/api/admin/users/" + id : "/api/admin/users";
      var method = id ? "PATCH" : "POST";
      K.request(path, { method: method, body: body })
        .then(function () {
          K.closeModal("adm-staf-modal");
          K.toast(id ? "Data staf diperbarui." : "Staf ditambahkan.");
          return load();
        })
        .catch(function (err) {
          if (err.message !== "sesi berakhir") {
            K.toast(err.message || "Gagal menyimpan staf.");
          }
        })
        .finally(function () {
          if (submit) {
            submit.disabled = false;
          }
        });
    });
  }

  if (pinForm) {
    pinForm.addEventListener("submit", function (event) {
      event.preventDefault();
      var id = document.getElementById("adm-pin-id").value;
      var pin = document.getElementById("adm-pin-value").value.trim();
      var submit = pinForm.querySelector('button[type="submit"]');
      if (submit) {
        submit.disabled = true;
      }
      K.request("/api/admin/users/" + id + "/pin", { method: "POST", body: { pin: pin } })
        .then(function () {
          K.closeModal("adm-pin-modal");
          K.toast("PIN diperbarui.");
        })
        .catch(function (err) {
          if (err.message !== "sesi berakhir") {
            K.toast(err.message || "Gagal mengganti PIN.");
          }
        })
        .finally(function () {
          if (submit) {
            submit.disabled = false;
          }
        });
    });
  }

  if (rowsBody) {
    rowsBody.addEventListener("click", function (event) {
      var button = event.target.closest("[data-action]");
      if (!button) {
        return;
      }
      var user = findUser(button.getAttribute("data-id"));
      if (!user) {
        return;
      }
      if (button.getAttribute("data-action") === "edit") {
        openStaffModal(user);
        return;
      }
      if (button.getAttribute("data-action") === "reset-pin") {
        document.getElementById("adm-pin-id").value = String(user.id);
        document.getElementById("adm-pin-user").textContent = user.nama;
        document.getElementById("adm-pin-value").value = "";
        K.openModal("adm-pin-modal");
      }
    });
  }

  ["adm-staf-search", "adm-staf-filter"].forEach(function (id) {
    var node = document.getElementById(id);
    if (node) {
      node.addEventListener("input", render);
      node.addEventListener("change", render);
    }
  });

  var addButton = document.getElementById("adm-staf-add");
  if (addButton) {
    addButton.addEventListener("click", function () {
      openStaffModal(null);
    });
  }

  load();
})();
