(function () {
  document.documentElement.classList.add("js-ready");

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

  // ===== Slider cerita & timeline =====
  var storyTrack = document.querySelector("[data-story-track]");
  var storySteps = document.querySelectorAll("[data-story-step]");
  var storyPrev = document.querySelector("[data-story-prev]");
  var storyNext = document.querySelector("[data-story-next]");

  if (storyTrack && storySteps.length) {
    var storySlides = storyTrack.querySelectorAll("[data-story-slide]");
    var storyIndex = 0;
    var storyScrollRaf = null;

    function updateStoryTimeline(index) {
      storyIndex = index;
      storySteps.forEach(function (step, k) {
        var active = k === index;
        var past = k < index;
        step.classList.toggle("is-active", active);
        step.classList.toggle("is-past", past);
        step.setAttribute("aria-current", active ? "step" : "false");
      });
    }

    function goToStorySlide(index) {
      var target = (index + storySlides.length) % storySlides.length;
      updateStoryTimeline(target);
      var width = storyTrack.clientWidth;
      if (width > 0) {
        storyTrack.scrollTo({ left: target * width, behavior: "smooth" });
      }
    }

    storyTrack.addEventListener("scroll", function () {
      if (storyScrollRaf) cancelAnimationFrame(storyScrollRaf);
      storyScrollRaf = requestAnimationFrame(function () {
        var width = storyTrack.clientWidth;
        if (!width) return;
        var idx = Math.round(storyTrack.scrollLeft / width);
        idx = Math.max(0, Math.min(storySlides.length - 1, idx));
        if (idx !== storyIndex) updateStoryTimeline(idx);
      });
    }, { passive: true });

    // Dukungan geser (drag) pakai mouse di desktop
    var dragStartX = 0;
    var dragStartScroll = 0;
    var isDragging = false;

    storyTrack.addEventListener("mousedown", function (e) {
      if (e.button !== 0) return;
      isDragging = true;
      dragStartX = e.clientX;
      dragStartScroll = storyTrack.scrollLeft;
      storyTrack.classList.add("is-dragging");
    });

    window.addEventListener("mousemove", function (e) {
      if (!isDragging) return;
      storyTrack.scrollLeft = dragStartScroll - (e.clientX - dragStartX);
    });

    window.addEventListener("mouseup", function () {
      if (!isDragging) return;
      isDragging = false;
      storyTrack.classList.remove("is-dragging");
      var width = storyTrack.clientWidth;
      if (width > 0) {
        var idx = Math.round(storyTrack.scrollLeft / width);
        idx = Math.max(0, Math.min(storySlides.length - 1, idx));
        goToStorySlide(idx);
      }
    });

    storySteps.forEach(function (step, k) {
      step.addEventListener("click", function () {
        goToStorySlide(k);
      });
    });

    if (storyPrev) {
      storyPrev.addEventListener("click", function () {
        goToStorySlide(storyIndex - 1);
      });
    }

    if (storyNext) {
      storyNext.addEventListener("click", function () {
        goToStorySlide(storyIndex + 1);
      });
    }

    updateStoryTimeline(0);
  }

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
  var revealItems = document.querySelectorAll("[data-reveal]");
  var reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  document.querySelectorAll("[data-reveal-stagger]").forEach(function (group) {
    var step = parseInt(group.getAttribute("data-reveal-stagger"), 10);
    if (isNaN(step)) step = 90;
    group.querySelectorAll("[data-reveal]").forEach(function (el, index) {
      if (!el.hasAttribute("data-reveal-delay")) {
        el.style.transitionDelay = index * step + "ms";
      }
    });
  });

  function countUp(el) {
    if (el.getAttribute("data-counted") === "true") return;
    el.setAttribute("data-counted", "true");
    var raw = el.getAttribute("data-count") || "";
    var match = raw.match(/\d+/);
    if (!match) return;
    var target = parseInt(match[0], 10);
    var prefix = raw.slice(0, match.index);
    var suffix = raw.slice(match.index + match[0].length);
    var duration = 1200;
    var startTime = null;

    function tick(now) {
      if (startTime === null) startTime = now;
      var progress = Math.min((now - startTime) / duration, 1);
      var eased = 1 - Math.pow(1 - progress, 3);
      el.textContent = prefix + Math.round(target * eased) + suffix;
      if (progress < 1) requestAnimationFrame(tick);
      else el.textContent = prefix + target + suffix;
    }

    requestAnimationFrame(tick);
  }

  if (!("IntersectionObserver" in window)) {
    revealItems.forEach(function (el) { el.classList.add("is-visible"); });
    if (!reduce) document.querySelectorAll("[data-count]").forEach(countUp);
    return;
  }

  if (reduce) {
    revealItems.forEach(function (el) { el.classList.add("is-visible"); });
    return;
  }

  var io = new IntersectionObserver(function (entries) {
    entries.forEach(function (entry) {
      if (!entry.isIntersecting) return;
      entry.target.classList.add("is-visible");
      var counter = entry.target.hasAttribute("data-count")
        ? entry.target
        : entry.target.querySelector("[data-count]");
      if (counter) countUp(counter);
      io.unobserve(entry.target);
    });
  }, { threshold: 0.2 });

  revealItems.forEach(function (el) { io.observe(el); });

  // ===== Status buka/tutup dinamis =====
  var statusBadge = document.querySelector("[data-open-status]");
  var todayDayEl = document.querySelector("[data-today-day]");

  function syncTodayDay() {
    if (!todayDayEl || typeof Intl === "undefined") return;
    try {
      var dayName = new Intl.DateTimeFormat("id-ID", {
        weekday: "long",
        timeZone: "Asia/Jakarta"
      }).format(new Date());
      if (dayName) {
        todayDayEl.textContent = dayName.charAt(0).toUpperCase() + dayName.slice(1);
      }
    } catch (e) {}
  }

  if (todayDayEl) {
    syncTodayDay();
  }

  if (statusBadge) {
    var statusUrl = statusBadge.getAttribute("data-status-url") || "/api/status";
    var statusLabel = statusBadge.querySelector("[data-open-status-label]");

    function refreshOpenStatus() {
      syncTodayDay();
      if (typeof fetch !== "function") return;
      fetch(statusUrl, { cache: "no-store" })
        .then(function (res) {
          if (!res.ok) return null;
          return res.json();
        })
        .then(function (data) {
          if (!data || typeof data.label !== "string" || typeof data.tone !== "string") return;
          if (statusLabel) statusLabel.textContent = data.label;
          statusBadge.setAttribute("data-tone", data.tone);
        })
        .catch(function () {});
    }

    setInterval(refreshOpenStatus, 60000);
    document.addEventListener("visibilitychange", function () {
      if (!document.hidden) refreshOpenStatus();
    });
  }
})();