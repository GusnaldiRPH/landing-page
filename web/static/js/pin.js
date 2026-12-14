(function () {
  "use strict";

  var PIN_LENGTH = 6;

  // Jam live WIB di topbar.
  var clockEls = document.querySelectorAll("[data-clock]");
  var timeFormatter = new Intl.DateTimeFormat("en-GB", {
    timeZone: "Asia/Jakarta",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });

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

  var form = document.getElementById("pin-form");
  if (!form) {
    return;
  }

  var input = document.getElementById("pin-input");
  var dots = Array.prototype.slice.call(document.querySelectorAll("[data-pin-dot]"));
  var card = form.closest(".pin-card");
  var digits = "";
  var submitting = false;

  function renderDots() {
    dots.forEach(function (dot, index) {
      dot.classList.toggle("is-filled", index < digits.length);
    });
  }

  function reset() {
    digits = "";
    if (input) {
      input.value = "";
    }
    renderDots();
  }

  function submit() {
    if (submitting) {
      return;
    }
    submitting = true;
    if (input) {
      input.value = digits;
    }
    form.submit();
  }

  function push(digit) {
    if (submitting || digits.length >= PIN_LENGTH) {
      return;
    }
    digits += digit;
    renderDots();
    if (digits.length === PIN_LENGTH) {
      submit();
    }
  }

  function backspace() {
    if (submitting || !digits.length) {
      return;
    }
    digits = digits.slice(0, -1);
    renderDots();
  }

  document.querySelectorAll("[data-pin-key]").forEach(function (button) {
    button.addEventListener("click", function () {
      push(button.getAttribute("data-pin-key"));
    });
  });

  document.querySelectorAll("[data-pin-action]").forEach(function (button) {
    button.addEventListener("click", function () {
      if (button.getAttribute("data-pin-action") === "clear") {
        reset();
      } else {
        backspace();
      }
    });
  });

  document.addEventListener("keydown", function (event) {
    if (event.key >= "0" && event.key <= "9") {
      push(event.key);
      event.preventDefault();
    } else if (event.key === "Backspace") {
      backspace();
      event.preventDefault();
    } else if (event.key === "Escape") {
      reset();
    }
  });

  // Jika server mengembalikan error, kosongkan PIN dan goyangkan kartu.
  if (document.querySelector("[data-pin-error]")) {
    reset();
    if (card) {
      card.classList.add("is-shaking");
      card.addEventListener("animationend", function handler() {
        card.classList.remove("is-shaking");
        card.removeEventListener("animationend", handler);
      });
    }
  }
})();
