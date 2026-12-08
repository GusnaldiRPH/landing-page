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

  // ===== Popup detail menu =====
  var menuModal = document.getElementById("menu-modal");
  var menuPhotos = document.querySelectorAll("[data-menu-photo]");
  if (menuModal && menuPhotos.length) {
    var modalImage = menuModal.querySelector("[data-menu-image]");
    var modalTag = menuModal.querySelector("[data-menu-tag]");
    var modalName = menuModal.querySelector("[data-menu-name]");
    var modalDesc = menuModal.querySelector("[data-menu-description]");
    var modalPrice = menuModal.querySelector("[data-menu-price]");
    var modalClose = menuModal.querySelector("[data-menu-close]");
    var lastPhoto = null;

    function openMenu(photo) {
      if (menuModal.open) return;
      lastPhoto = photo;
      modalImage.src = photo.getAttribute("data-image") || "";
      modalImage.alt = photo.getAttribute("data-name") || "";
      modalTag.textContent = photo.getAttribute("data-tag") || "";
      modalName.textContent = photo.getAttribute("data-name") || "";
      modalDesc.textContent = photo.getAttribute("data-description") || "";
      modalPrice.textContent = photo.getAttribute("data-price") || "";
      menuModal.showModal();
    }

    document.addEventListener("click", function (e) {
      var photo = e.target.closest("[data-menu-photo]");
      if (photo) openMenu(photo);
    });

    if (modalClose) {
      modalClose.addEventListener("click", function () { menuModal.close(); });
    }

    menuModal.addEventListener("click", function (e) {
      if (e.target === menuModal) menuModal.close();
    });

    menuModal.addEventListener("close", function () {
      if (lastPhoto) lastPhoto.focus();
    });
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