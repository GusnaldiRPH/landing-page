(function () {
  var header = document.getElementById("site-header");
  var toggle = document.getElementById("menu-toggle");
  var mobileNav = document.getElementById("mobile-nav");

  // Header berubah gaya setelah halaman di-scroll
  function onScroll() {
    header.classList.toggle("site-header--scrolled", window.scrollY > 24);
  }
  onScroll();
  window.addEventListener("scroll", onScroll, { passive: true });

  // Menu mobile (hamburger)
  function setMenu(open) {
    mobileNav.hidden = !open;
    toggle.classList.toggle("is-open", open);
    header.classList.toggle("is-menu-open", open);
    toggle.setAttribute("aria-expanded", String(open));
    toggle.setAttribute("aria-label", open ? "Tutup menu" : "Buka menu");
  }
  toggle.addEventListener("click", function () {
    setMenu(mobileNav.hidden);
  });
  mobileNav.addEventListener("click", function (e) {
    if (e.target.closest("a")) setMenu(false);
  });
  document.addEventListener("keydown", function (e) {
    if (e.key === "Escape") setMenu(false);
  });

  // ===== Carousel ulasan =====
  var reviewStage = document.querySelector(".reviews-stage");
  if (reviewStage) {
    var slides = reviewStage.querySelectorAll(".review-slide");
    var dots = document.querySelectorAll(".review-dot");
    var playBtn = document.querySelector("[data-review-play]");
    var reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    var current = 0;
    var timer = null;
    var playing = true;
    var DELAY = 7000;

    function showReview(i) {
      current = (i + slides.length) % slides.length;
      slides.forEach(function (slide, k) {
        var active = k === current;
        slide.classList.toggle("is-active", active);
        slide.setAttribute("aria-hidden", active ? "false" : "true");
      });
      dots.forEach(function (dot, k) {
        dot.classList.toggle("is-active", k === current);
        dot.setAttribute("aria-current", k === current ? "true" : "false");
      });
    }

    function stopReviews() {
      if (timer) {
        clearInterval(timer);
        timer = null;
      }
    }

    function startReviews() {
      stopReviews();
      if (playing && !reduceMotion) {
        timer = setInterval(function () { showReview(current + 1); }, DELAY);
      }
    }

    function setPlaying(state) {
      playing = state;
      if (playBtn) {
        playBtn.classList.toggle("is-paused", !playing);
        playBtn.setAttribute("aria-label", playing ? "Jeda ulasan" : "Mainkan ulasan");
        playBtn.setAttribute("aria-pressed", playing ? "true" : "false");
      }
      if (playing) startReviews();
      else stopReviews();
    }

    dots.forEach(function (dot, k) {
      dot.addEventListener("click", function () {
        showReview(k);
        startReviews();
      });
    });

    if (playBtn) {
      playBtn.addEventListener("click", function () { setPlaying(!playing); });
    }

    var reviewSection = reviewStage.closest("section");
    reviewSection.addEventListener("mouseenter", stopReviews);
    reviewSection.addEventListener("mouseleave", function () {
      if (playing) startReviews();
    });

    startReviews();
  }

  // ===== Menu kolom editorial + detail =====
  var menuPhotos = document.querySelectorAll("[data-menu-photo]");
  if (menuPhotos.length) {
    var menuExpand = document.getElementById("menu-expand");
    var expandImage = menuExpand && menuExpand.querySelector("[data-menu-expand-image]");
    var expandTag = menuExpand && menuExpand.querySelector("[data-menu-expand-tag]");
    var expandName = menuExpand && menuExpand.querySelector("[data-menu-expand-name]");
    var expandDesc = menuExpand && menuExpand.querySelector("[data-menu-expand-description]");
    var expandPrice = menuExpand && menuExpand.querySelector("[data-menu-expand-price]");
    var expandPanel = menuExpand && menuExpand.querySelector(".menu-expand__panel");
    var expandCloseEls = menuExpand ? menuExpand.querySelectorAll("[data-menu-expand-close]") : [];
    var expandReturnFocus = null;
    var expandLoadToken = 0;

    // Muat gambar dulu, lalu tampilkan. Frame lama dibuang agar tidak sempat
    // memperlihatkan gambar menu sebelumnya saat modal baru dibuka.
    function showExpandImage(src, alt) {
      if (!expandImage) return;
      var token = ++expandLoadToken;
      expandImage.alt = alt;
      expandImage.classList.add("is-loading");
      expandImage.removeAttribute("src");

      var preload = new Image();
      preload.onload = function () {
        if (token !== expandLoadToken) return;
        expandImage.src = src;
        var reveal = function () {
          if (token !== expandLoadToken) return;
          expandImage.classList.remove("is-loading");
        };
        if (typeof expandImage.decode === "function") {
          expandImage.decode().then(reveal, reveal);
        } else {
          reveal();
        }
      };
      preload.onerror = function () {
        if (token !== expandLoadToken) return;
        expandImage.classList.remove("is-loading");
      };
      preload.src = src;
    }

    // Preload semua gambar menu setelah halaman siap agar klik pertama instan.
    function preloadMenuImages() {
      menuPhotos.forEach(function (photo) {
        var src = photo.getAttribute("data-image");
        if (src) new Image().src = src;
      });
    }
    if (document.readyState === "complete") {
      preloadMenuImages();
    } else {
      window.addEventListener("load", preloadMenuImages, { once: true });
    }

    function openExpand(photo) {
      if (!menuExpand) return;
      expandReturnFocus = document.activeElement;
      if (expandImage) {
        showExpandImage(
          photo.getAttribute("data-image") || "",
          photo.getAttribute("data-name") || ""
        );
      }
      if (expandTag) expandTag.textContent = photo.getAttribute("data-tag") || "";
      if (expandName) expandName.textContent = photo.getAttribute("data-name") || "";
      if (expandDesc) expandDesc.textContent = photo.getAttribute("data-description") || "";
      if (expandPrice) expandPrice.textContent = photo.getAttribute("data-price") || "";
      menuExpand.hidden = false;
      document.body.classList.add("menu-expand-open");
      var focusTarget = menuExpand.querySelector("[data-menu-expand-close]");
      if (focusTarget) focusTarget.focus();
    }

    function closeExpand() {
      if (!menuExpand || menuExpand.hidden) return;
      menuExpand.hidden = true;
      document.body.classList.remove("menu-expand-open");
      if (expandReturnFocus && typeof expandReturnFocus.focus === "function") {
        expandReturnFocus.focus();
      }
      expandReturnFocus = null;
    }

    document.addEventListener("click", function (e) {
      var photo = e.target.closest("[data-menu-photo]");
      if (photo) openExpand(photo);
    });

    expandCloseEls.forEach(function (el) {
      el.addEventListener("click", closeExpand);
    });

    document.addEventListener("keydown", function (e) {
      if (e.key !== "Escape") return;
      if (menuExpand && !menuExpand.hidden) {
        e.preventDefault();
        closeExpand();
      }
    });

    if (expandPanel) {
      expandPanel.addEventListener("keydown", function (e) {
        if (e.key !== "Tab") return;
        var focusables = expandPanel.querySelectorAll(
          'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])'
        );
        if (!focusables.length) return;
        var first = focusables[0];
        var last = focusables[focusables.length - 1];
        if (e.shiftKey && document.activeElement === first) {
          e.preventDefault();
          last.focus();
        } else if (!e.shiftKey && document.activeElement === last) {
          e.preventDefault();
          first.focus();
        }
      });
    }
  }

  // Efek muncul halus saat elemen masuk layar
  var items = document.querySelectorAll(".reveal");
  var reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  if (!("IntersectionObserver" in window) || reduce) {
    items.forEach(function (el) { el.classList.add("is-visible"); });
    return;
  }
  var io = new IntersectionObserver(function (entries) {
    entries.forEach(function (entry) {
      if (entry.isIntersecting) {
        entry.target.classList.add("is-visible");
        io.unobserve(entry.target);
      }
    });
  }, { threshold: 0.12 });
  items.forEach(function (el) { io.observe(el); });
})();