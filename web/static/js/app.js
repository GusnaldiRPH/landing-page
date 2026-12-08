(function () {
  var header = document.getElementById("site-header");
  var toggle = document.getElementById("menu-toggle");
  var mobileNav = document.getElementById("mobile-nav");

  // ===== Menu halaman aktif (scroll-spy) =====
  var navLinks = document.querySelectorAll("[data-nav-link]");
  var sections = [];
  navLinks.forEach(function (link) {
    var href = link.getAttribute("href");
    if (!href || href.charAt(0) !== "#") return;
    var exists = sections.some(function (item) { return item.id === href; });
    if (exists) return;
    var section = document.querySelector(href);
    if (section) sections.push({ id: href, el: section });
  });

  function setActive(id) {
    navLinks.forEach(function (link) {
      var active = link.getAttribute("href") === id;
      link.classList.toggle("is-active", active);
      if (active) link.setAttribute("aria-current", "page");
      else link.removeAttribute("aria-current");
    });
  }

  function updateActive() {
    if (!sections.length) return;
    var offset = header.offsetHeight + 24;
    var current = sections[0].id;
    sections.forEach(function (item) {
      if (item.el.getBoundingClientRect().top <= offset) current = item.id;
    });
    setActive(current);
  }

  // ===== Header berubah gaya setelah scroll =====
  function onScroll() {
    header.classList.toggle("scrolled", window.scrollY > 10);
    updateActive();
  }
  onScroll();
  window.addEventListener("scroll", onScroll, { passive: true });
  window.addEventListener("resize", updateActive);

  // ===== Menu mobile (hamburger) =====
  var desktop = window.matchMedia("(min-width: 768px)");
  var isOpen = false;

  function setMenu(open) {
    isOpen = open;
    toggle.classList.toggle("is-open", open);
    header.classList.toggle("is-menu-open", open);
    mobileNav.classList.toggle("is-open", open);
    mobileNav.setAttribute("aria-hidden", open ? "false" : "true");
    toggle.setAttribute("aria-expanded", String(open));
    toggle.setAttribute("aria-label", open ? "Tutup menu" : "Buka menu");
    document.body.classList.toggle("menu-open", open);
    if (open) {
      var firstLink = mobileNav.querySelector("a");
      if (firstLink) firstLink.focus();
    } else if (mobileNav.contains(document.activeElement)) {
      toggle.focus();
    }
  }

  toggle.addEventListener("click", function () {
    setMenu(!isOpen);
  });
  mobileNav.addEventListener("click", function (e) {
    if (e.target.closest("a")) setMenu(false);
  });
  document.addEventListener("keydown", function (e) {
    if (e.key === "Escape" && isOpen) {
      e.preventDefault();
      setMenu(false);
    }
  });

  function closeOnDesktop(e) {
    if (e.matches && isOpen) setMenu(false);
  }
  if (desktop.addEventListener) desktop.addEventListener("change", closeOnDesktop);
  else if (desktop.addListener) desktop.addListener(closeOnDesktop);

  setMenu(false);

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
  var menuModal = document.getElementById("menu-modal");
  var menuPhotos = document.querySelectorAll("[data-menu-photo]");
  if (menuModal && menuPhotos.length) {
    var modalImage = menuModal.querySelector("[data-menu-image]");
    var modalTag = menuModal.querySelector("[data-menu-tag]");
    var modalName = menuModal.querySelector("[data-menu-name]");
    var modalDesc = menuModal.querySelector("[data-menu-description]");
    var modalPrice = menuModal.querySelector("[data-menu-price]");
    var modalClose = menuModal.querySelector("[data-menu-close]");
    var modalReturnFocus = null;

    var menuExpand = document.getElementById("menu-expand");
    var expandImage = menuExpand && menuExpand.querySelector("[data-menu-expand-image]");
    var expandTag = menuExpand && menuExpand.querySelector("[data-menu-expand-tag]");
    var expandName = menuExpand && menuExpand.querySelector("[data-menu-expand-name]");
    var expandDesc = menuExpand && menuExpand.querySelector("[data-menu-expand-description]");
    var expandPrice = menuExpand && menuExpand.querySelector("[data-menu-expand-price]");
    var expandOpen = menuExpand && menuExpand.querySelector("[data-menu-open]");
    var expandPanel = menuExpand && menuExpand.querySelector(".menu-expand__panel");
    var expandCloseEls = menuExpand ? menuExpand.querySelectorAll("[data-menu-expand-close]") : [];
    var currentPhoto = null;
    var expandReturnFocus = null;

    function openMenu(photo) {
      if (menuModal.open) return;
      modalReturnFocus = document.activeElement;
      modalImage.src = photo.getAttribute("data-image") || "";
      modalImage.alt = photo.getAttribute("data-name") || "";
      modalTag.textContent = photo.getAttribute("data-tag") || "";
      modalName.textContent = photo.getAttribute("data-name") || "";
      modalDesc.textContent = photo.getAttribute("data-description") || "";
      modalPrice.textContent = photo.getAttribute("data-price") || "";
      menuModal.showModal();
    }

    function openExpand(photo) {
      if (!menuExpand) {
        openMenu(photo);
        return;
      }
      currentPhoto = photo;
      expandReturnFocus = document.activeElement;
      if (expandImage) {
        expandImage.src = photo.getAttribute("data-image") || "";
        expandImage.alt = photo.getAttribute("data-name") || "";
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
      currentPhoto = null;
    }

    document.addEventListener("click", function (e) {
      var photo = e.target.closest("[data-menu-photo]");
      if (photo) openExpand(photo);
    });

    expandCloseEls.forEach(function (el) {
      el.addEventListener("click", closeExpand);
    });

    if (expandOpen) {
      expandOpen.addEventListener("click", function () {
        if (currentPhoto) openMenu(currentPhoto);
      });
    }

    document.addEventListener("keydown", function (e) {
      if (e.key !== "Escape") return;
      if (menuModal.open) return;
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

    if (modalClose) {
      modalClose.addEventListener("click", function () { menuModal.close(); });
    }

    menuModal.addEventListener("click", function (e) {
      if (e.target === menuModal) menuModal.close();
    });

    menuModal.addEventListener("close", function () {
      if (modalReturnFocus && typeof modalReturnFocus.focus === "function") {
        modalReturnFocus.focus();
      }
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