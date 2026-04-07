(function() {
  'use strict';

  var script = document.currentScript || document.querySelector('script[data-project]');
  if (!script) return;

  // ---------------------------------------------------------------------------
  // Configuration
  // ---------------------------------------------------------------------------
  var config = {
    project: script.getAttribute('data-project'),
    apiUrl: script.getAttribute('data-api-url') || script.src.replace(/\/sdk\/analytics\.js.*$/, '/api/v1/public/analytics'),
    batchInterval: parseInt(script.getAttribute('data-batch-interval') || '5000', 10),
    hoverThreshold: parseInt(script.getAttribute('data-hover-threshold') || '500', 10),
    debug: script.getAttribute('data-debug') === 'true'
  };

  if (!config.project) return;

  // ---------------------------------------------------------------------------
  // Helpers
  // ---------------------------------------------------------------------------
  function uuid() {
    if (typeof crypto !== 'undefined' && crypto.randomUUID) {
      return crypto.randomUUID();
    }
    return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function(c) {
      var r = (Math.random() * 16) | 0;
      var v = c === 'x' ? r : (r & 0x3) | 0x8;
      return v.toString(16);
    });
  }

  function log() {
    if (config.debug && typeof console !== 'undefined') {
      var args = Array.prototype.slice.call(arguments);
      args.unshift('[NJI Analytics]');
      console.log.apply(console, args);
    }
  }

  function now() {
    return new Date().toISOString();
  }

  function clamp(val, min, max) {
    return Math.min(Math.max(val, min), max);
  }

  // ---------------------------------------------------------------------------
  // Identity
  // ---------------------------------------------------------------------------
  var visitorId;
  try {
    visitorId = localStorage.getItem('_nji_vid');
    if (!visitorId) {
      visitorId = uuid();
      localStorage.setItem('_nji_vid', visitorId);
    }
  } catch (e) {
    visitorId = uuid();
  }

  var sessionId;
  try {
    sessionId = sessionStorage.getItem('_nji_sid');
    if (!sessionId) {
      sessionId = uuid();
      sessionStorage.setItem('_nji_sid', sessionId);
    }
  } catch (e) {
    sessionId = uuid();
  }

  // ---------------------------------------------------------------------------
  // Event queue & batching
  // ---------------------------------------------------------------------------
  var queue = [];
  var hasConversion = false;
  var maxScrollDepth = 0;
  var sessionStartTime = Date.now();
  var engagementTime = 0;
  var lastEngagementTick = 0;
  var pageVisible = !document.hidden;

  function track(type, elementInfo, data) {
    var event = {
      type: type,
      timestamp: now(),
      element: elementInfo || null,
      data: data || {}
    };
    queue.push(event);
    log('track', type, event);
  }

  function sendBatch() {
    if (queue.length === 0) return;

    var batch = queue.splice(0, queue.length);
    var payload = JSON.stringify({
      session_id: sessionId,
      visitor_id: visitorId,
      project: config.project,
      events: batch
    });

    var url = config.apiUrl + '/events';

    // Try sendBeacon first for reliability (especially on page unload)
    if (typeof navigator !== 'undefined' && navigator.sendBeacon) {
      var blob = new Blob([payload], { type: 'application/json' });
      var sent = navigator.sendBeacon(url, blob);
      if (sent) {
        log('batch sent via sendBeacon', batch.length, 'events');
        return;
      }
    }

    // Fallback to fetch
    try {
      fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: payload,
        keepalive: true
      }).catch(function() {
        log('batch send failed (fetch)');
      });
      log('batch sent via fetch', batch.length, 'events');
    } catch (e) {
      log('batch send error', e);
    }
  }

  function sendSession(action, extra) {
    var payload = {
      session_id: sessionId,
      visitor_id: visitorId,
      project: config.project,
      action: action
    };

    if (extra) {
      for (var key in extra) {
        if (extra.hasOwnProperty(key)) {
          payload[key] = extra[key];
        }
      }
    }

    var url = config.apiUrl + '/session';
    var body = JSON.stringify(payload);

    if (typeof navigator !== 'undefined' && navigator.sendBeacon) {
      var blob = new Blob([body], { type: 'application/json' });
      var sent = navigator.sendBeacon(url, blob);
      if (sent) {
        log('session signal sent via sendBeacon', action);
        return;
      }
    }

    try {
      fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: body,
        keepalive: true
      }).catch(function() {
        log('session signal send failed (fetch)');
      });
      log('session signal sent via fetch', action);
    } catch (e) {
      log('session signal error', e);
    }
  }

  // ---------------------------------------------------------------------------
  // Element identification
  // ---------------------------------------------------------------------------
  function getSelector(el) {
    if (!el || el === document.body || el === document.documentElement) return 'body';
    var parts = [];
    var current = el;
    var maxDepth = 5;
    while (current && current !== document.body && maxDepth > 0) {
      var part = current.tagName.toLowerCase();
      if (current.id) {
        part = '#' + current.id;
        parts.unshift(part);
        break;
      }
      var classes = current.className;
      if (typeof classes === 'string' && classes.trim()) {
        var classList = classes.trim().split(/\s+/).slice(0, 3);
        part += '.' + classList.join('.');
      }
      // Add nth-child for disambiguation
      var parent = current.parentElement;
      if (parent) {
        var siblings = parent.children;
        var index = 0;
        for (var i = 0; i < siblings.length; i++) {
          if (siblings[i] === current) {
            index = i + 1;
            break;
          }
        }
        if (siblings.length > 1) {
          part += ':nth-child(' + index + ')';
        }
      }
      parts.unshift(part);
      current = parent;
      maxDepth--;
    }
    return parts.join(' > ');
  }

  function getClosestSection(el) {
    var current = el;
    while (current && current !== document.body) {
      if (current.getAttribute && current.getAttribute('data-section')) {
        return current.getAttribute('data-section');
      }
      var tag = current.tagName ? current.tagName.toLowerCase() : '';
      if (tag === 'section' || tag === 'article') {
        return current.getAttribute('data-section') || current.id || current.getAttribute('aria-label') || tag;
      }
      current = current.parentElement;
    }
    return '';
  }

  function getElementInfo(el) {
    if (!el || !el.tagName) return null;
    var text = '';
    try {
      text = (el.textContent || el.innerText || '').trim().substring(0, 200);
    } catch (e) {
      // Ignore
    }
    var classes = '';
    if (typeof el.className === 'string') {
      classes = el.className.trim();
    }
    return {
      selector: getSelector(el),
      tag: el.tagName.toLowerCase(),
      id: el.id || '',
      classes: classes,
      text: text,
      section: getClosestSection(el)
    };
  }

  // ---------------------------------------------------------------------------
  // Device info
  // ---------------------------------------------------------------------------
  function getDeviceInfo() {
    var ua = navigator.userAgent || '';
    var device_type = 'desktop';
    if (/Mobi|Android|iPhone|iPad|iPod/i.test(ua)) {
      device_type = /iPad|Tablet/i.test(ua) ? 'tablet' : 'mobile';
    }

    var browser = 'unknown';
    if (/Edg\//i.test(ua)) browser = 'Edge';
    else if (/OPR\//i.test(ua) || /Opera/i.test(ua)) browser = 'Opera';
    else if (/YaBrowser/i.test(ua)) browser = 'Yandex';
    else if (/Chrome/i.test(ua)) browser = 'Chrome';
    else if (/Safari/i.test(ua) && !/Chrome/i.test(ua)) browser = 'Safari';
    else if (/Firefox/i.test(ua)) browser = 'Firefox';
    else if (/MSIE|Trident/i.test(ua)) browser = 'IE';

    var os = 'unknown';
    if (/Windows/i.test(ua)) os = 'Windows';
    else if (/Mac OS X/i.test(ua)) os = 'macOS';
    else if (/iPhone|iPad|iPod/i.test(ua)) os = 'iOS';
    else if (/Android/i.test(ua)) os = 'Android';
    else if (/Linux/i.test(ua)) os = 'Linux';

    return {
      device_type: device_type,
      browser: browser,
      os: os,
      screen_width: window.screen ? window.screen.width : 0,
      screen_height: window.screen ? window.screen.height : 0
    };
  }

  // ---------------------------------------------------------------------------
  // UTM parsing
  // ---------------------------------------------------------------------------
  function getUTM() {
    try {
      var params = new URLSearchParams(window.location.search);
      return {
        utm_source: params.get('utm_source') || '',
        utm_medium: params.get('utm_medium') || '',
        utm_campaign: params.get('utm_campaign') || '',
        utm_term: params.get('utm_term') || '',
        utm_content: params.get('utm_content') || ''
      };
    } catch (e) {
      return {
        utm_source: '',
        utm_medium: '',
        utm_campaign: '',
        utm_term: '',
        utm_content: ''
      };
    }
  }

  // ---------------------------------------------------------------------------
  // 1. Pageview tracking
  // ---------------------------------------------------------------------------
  function trackPageview() {
    track('pageview', null, {
      url: window.location.href,
      title: document.title,
      referrer: document.referrer
    });
  }

  // ---------------------------------------------------------------------------
  // 2. Scroll depth tracking (milestones: 25, 50, 75, 100)
  // ---------------------------------------------------------------------------
  var scrollMilestones = {};
  var scrollTicking = false;

  function getScrollPercent() {
    var docHeight = Math.max(
      document.body.scrollHeight || 0,
      document.documentElement.scrollHeight || 0,
      document.body.offsetHeight || 0,
      document.documentElement.offsetHeight || 0
    );
    var winHeight = window.innerHeight || document.documentElement.clientHeight || 0;
    var scrollTop = window.pageYOffset || document.documentElement.scrollTop || 0;
    if (docHeight <= winHeight) return 100;
    return Math.round((scrollTop / (docHeight - winHeight)) * 100);
  }

  function checkScrollMilestones() {
    var percent = getScrollPercent();
    if (percent > maxScrollDepth) {
      maxScrollDepth = percent;
    }
    var milestones = [25, 50, 75, 100];
    for (var i = 0; i < milestones.length; i++) {
      var m = milestones[i];
      if (percent >= m && !scrollMilestones[m]) {
        scrollMilestones[m] = true;
        track('scroll', null, { depth: m });
      }
    }
    scrollTicking = false;
  }

  function onScroll() {
    if (!scrollTicking) {
      scrollTicking = true;
      if (typeof requestAnimationFrame !== 'undefined') {
        requestAnimationFrame(checkScrollMilestones);
      } else {
        setTimeout(checkScrollMilestones, 100);
      }
    }
  }

  // ---------------------------------------------------------------------------
  // 3. Click tracking (interactive elements only)
  // ---------------------------------------------------------------------------
  function isInteractive(el) {
    if (!el || !el.tagName) return false;
    var tag = el.tagName.toLowerCase();
    if (tag === 'a' || tag === 'button') return true;
    if (tag === 'input' && el.type === 'submit') return true;
    if (el.getAttribute && el.getAttribute('role') === 'button') return true;
    // Check parents up to 3 levels for wrapping anchors/buttons
    var parent = el.parentElement;
    var depth = 0;
    while (parent && depth < 3) {
      var parentTag = parent.tagName ? parent.tagName.toLowerCase() : '';
      if (parentTag === 'a' || parentTag === 'button') return true;
      if (parent.getAttribute && parent.getAttribute('role') === 'button') return true;
      parent = parent.parentElement;
      depth++;
    }
    return false;
  }

  function findInteractiveParent(el) {
    var current = el;
    var depth = 0;
    while (current && depth < 4) {
      if (!current.tagName) { current = current.parentElement; depth++; continue; }
      var tag = current.tagName.toLowerCase();
      if (tag === 'a' || tag === 'button') return current;
      if (tag === 'input' && current.type === 'submit') return current;
      if (current.getAttribute && current.getAttribute('role') === 'button') return current;
      current = current.parentElement;
      depth++;
    }
    return el;
  }

  // Rage click tracking state
  var clickTimestamps = {};
  var RAGE_CLICK_COUNT = 3;
  var RAGE_CLICK_WINDOW = 1000;

  function onDocumentClick(e) {
    var target = e.target;
    if (!isInteractive(target)) return;

    var el = findInteractiveParent(target);
    var info = getElementInfo(el);
    if (!info) return;

    track('click', info, {});

    // Check for form submit button (mark conversion)
    var tag = el.tagName ? el.tagName.toLowerCase() : '';
    if (tag === 'input' && el.type === 'submit') {
      hasConversion = true;
    }

    // Rage click detection
    var selector = info.selector;
    var nowMs = Date.now();
    if (!clickTimestamps[selector]) {
      clickTimestamps[selector] = [];
    }
    clickTimestamps[selector].push(nowMs);
    // Keep only recent timestamps
    clickTimestamps[selector] = clickTimestamps[selector].filter(function(t) {
      return (nowMs - t) < RAGE_CLICK_WINDOW;
    });
    if (clickTimestamps[selector].length >= RAGE_CLICK_COUNT) {
      track('rage_click', info, { click_count: clickTimestamps[selector].length });
      clickTimestamps[selector] = [];
    }
  }

  // ---------------------------------------------------------------------------
  // 4. Hover tracking (interactive elements, with threshold)
  // ---------------------------------------------------------------------------
  var hoverTimers = {};

  function onMouseEnter(e) {
    var target = e.target;
    if (!isInteractive(target)) return;

    var el = findInteractiveParent(target);
    var selector = getSelector(el);
    hoverTimers[selector] = {
      timer: setTimeout(function() {
        var info = getElementInfo(el);
        if (info) {
          track('hover', info, { duration_ms: config.hoverThreshold });
        }
        delete hoverTimers[selector];
      }, config.hoverThreshold),
      el: el
    };
  }

  function onMouseLeave(e) {
    var target = e.target;
    if (!target) return;
    var el = findInteractiveParent(target);
    var selector = getSelector(el);
    if (hoverTimers[selector]) {
      clearTimeout(hoverTimers[selector].timer);
      delete hoverTimers[selector];
    }
  }

  // ---------------------------------------------------------------------------
  // 5. Form focus tracking
  // ---------------------------------------------------------------------------
  var focusStartTimes = {};

  function onFocusIn(e) {
    var target = e.target;
    if (!target || !target.tagName) return;
    var tag = target.tagName.toLowerCase();
    if (tag !== 'input' && tag !== 'textarea' && tag !== 'select') return;
    if (target.type === 'submit' || target.type === 'button' || target.type === 'hidden') return;

    var selector = getSelector(target);
    focusStartTimes[selector] = Date.now();
    track('form_focus', getElementInfo(target), { field_type: target.type || tag });
  }

  function onFocusOut(e) {
    var target = e.target;
    if (!target || !target.tagName) return;
    var tag = target.tagName.toLowerCase();
    if (tag !== 'input' && tag !== 'textarea' && tag !== 'select') return;
    if (target.type === 'submit' || target.type === 'button' || target.type === 'hidden') return;

    var selector = getSelector(target);
    var duration = 0;
    if (focusStartTimes[selector]) {
      duration = Date.now() - focusStartTimes[selector];
      delete focusStartTimes[selector];
    }
    track('form_blur', getElementInfo(target), { duration_ms: duration, field_type: target.type || tag });
  }

  // ---------------------------------------------------------------------------
  // 6. Form submit tracking
  // ---------------------------------------------------------------------------
  function onFormSubmit(e) {
    var form = e.target;
    if (!form || !form.tagName || form.tagName.toLowerCase() !== 'form') return;

    hasConversion = true;
    var info = getElementInfo(form);
    var formName = form.getAttribute('data-form-name') ||
                   form.getAttribute('name') ||
                   form.getAttribute('id') || '';
    track('form_submit', info, { form_name: formName });
  }

  // ---------------------------------------------------------------------------
  // 7. Text copy tracking
  // ---------------------------------------------------------------------------
  function onCopy(e) {
    var selection = '';
    try {
      selection = window.getSelection().toString().substring(0, 200);
    } catch (err) {
      // Ignore
    }
    var target = null;
    if (e.target && e.target.tagName) {
      target = getElementInfo(e.target);
    }
    track('copy', target, { text: selection });
  }

  // ---------------------------------------------------------------------------
  // 8. Section visibility tracking (IntersectionObserver)
  // ---------------------------------------------------------------------------
  var sectionEntryTimes = {};
  var sectionObserver = null;

  function initSectionObserver() {
    if (typeof IntersectionObserver === 'undefined') return;

    sectionObserver = new IntersectionObserver(function(entries) {
      for (var i = 0; i < entries.length; i++) {
        var entry = entries[i];
        var el = entry.target;
        var sectionName = el.getAttribute('data-section') ||
                          el.id ||
                          el.getAttribute('aria-label') ||
                          el.tagName.toLowerCase();
        var selector = getSelector(el);

        if (entry.isIntersecting) {
          sectionEntryTimes[selector] = Date.now();
          track('section_view', {
            selector: selector,
            tag: el.tagName.toLowerCase(),
            id: el.id || '',
            classes: typeof el.className === 'string' ? el.className.trim() : '',
            text: '',
            section: sectionName
          }, { action: 'enter' });
        } else {
          var duration = 0;
          if (sectionEntryTimes[selector]) {
            duration = Date.now() - sectionEntryTimes[selector];
            delete sectionEntryTimes[selector];
          }
          track('section_view', {
            selector: selector,
            tag: el.tagName.toLowerCase(),
            id: el.id || '',
            classes: typeof el.className === 'string' ? el.className.trim() : '',
            text: '',
            section: sectionName
          }, { action: 'exit', duration: Math.round(duration / 1000) });
        }
      }
    }, { threshold: [0.3] });

    // Observe section/article elements, [data-section], main > [id]
    var selectors = 'section, article, [data-section], main > [id]';
    try {
      var elements = document.querySelectorAll(selectors);
      for (var j = 0; j < elements.length; j++) {
        sectionObserver.observe(elements[j]);
      }
    } catch (e) {
      log('section observer init error', e);
    }
  }

  // ---------------------------------------------------------------------------
  // 9. Rage click tracking (handled in click tracker above)
  // ---------------------------------------------------------------------------

  // ---------------------------------------------------------------------------
  // 10. Engagement time tracking
  // ---------------------------------------------------------------------------
  var ENGAGEMENT_HEARTBEAT = 5000; // 5 seconds

  function startEngagementTracking() {
    lastEngagementTick = Date.now();

    setInterval(function() {
      if (pageVisible) {
        var delta = Date.now() - lastEngagementTick;
        engagementTime += Math.min(delta, ENGAGEMENT_HEARTBEAT + 1000);
      }
      lastEngagementTick = Date.now();
    }, ENGAGEMENT_HEARTBEAT);

    document.addEventListener('visibilitychange', function() {
      if (document.hidden) {
        // Page became hidden — capture remaining engagement time
        if (pageVisible) {
          engagementTime += Date.now() - lastEngagementTick;
        }
        pageVisible = false;
      } else {
        pageVisible = true;
        lastEngagementTick = Date.now();
      }
    });
  }

  // ---------------------------------------------------------------------------
  // Session lifecycle
  // ---------------------------------------------------------------------------
  function startSession() {
    var device = getDeviceInfo();
    var utm = getUTM();

    var extra = {
      page_url: window.location.href,
      page_title: document.title,
      referrer: document.referrer,
      device_type: device.device_type,
      browser: device.browser,
      os: device.os,
      screen_width: device.screen_width,
      screen_height: device.screen_height,
      utm_source: utm.utm_source,
      utm_medium: utm.utm_medium,
      utm_campaign: utm.utm_campaign,
      utm_term: utm.utm_term,
      utm_content: utm.utm_content
    };

    sendSession('start', extra);
    log('session started', sessionId);
  }

  function endSession() {
    // Flush remaining events
    sendBatch();

    var duration = Math.round((Date.now() - sessionStartTime) / 1000);
    sendSession('end', {
      duration: duration,
      max_scroll_depth: maxScrollDepth,
      has_conversion: hasConversion
    });
    log('session ended', { duration: duration, maxScroll: maxScrollDepth, conversion: hasConversion });
  }

  // ---------------------------------------------------------------------------
  // Initialization
  // ---------------------------------------------------------------------------
  function init() {
    // Pageview
    trackPageview();

    // Scroll
    window.addEventListener('scroll', onScroll, { passive: true });

    // Clicks
    document.addEventListener('click', onDocumentClick, true);

    // Hover
    document.addEventListener('mouseenter', onMouseEnter, true);
    document.addEventListener('mouseleave', onMouseLeave, true);

    // Form focus
    document.addEventListener('focusin', onFocusIn, true);
    document.addEventListener('focusout', onFocusOut, true);

    // Form submit
    document.addEventListener('submit', onFormSubmit, true);

    // Text copy
    document.addEventListener('copy', onCopy, true);

    // Section visibility
    initSectionObserver();

    // Engagement time
    startEngagementTracking();

    // Session start
    startSession();

    // Batch timer
    setInterval(sendBatch, config.batchInterval);

    // Session end on page unload
    window.addEventListener('beforeunload', function() {
      endSession();
    });

    // Also use visibilitychange as a backup for mobile browsers
    document.addEventListener('visibilitychange', function() {
      if (document.visibilityState === 'hidden') {
        endSession();
      }
    });

    log('initialized', config);
  }

  // Start when DOM is ready
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
