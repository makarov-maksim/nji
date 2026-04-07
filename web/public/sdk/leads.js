(function() {
  var script = document.currentScript || document.querySelector('script[data-project]');
  if (!script) return;

  var config = {
    project: script.getAttribute('data-project'),
    form: script.getAttribute('data-form') || 'form',
    apiUrl: script.getAttribute('data-api-url') || script.src.replace(/\/sdk\/leads\.js.*$/, '/api/v1/public/leads'),
    successText: script.getAttribute('data-success-text') || '\u0417\u0430\u044f\u0432\u043a\u0430 \u043e\u0442\u043f\u0440\u0430\u0432\u043b\u0435\u043d\u0430!',
    errorText: script.getAttribute('data-error-text') || '\u041e\u0448\u0438\u0431\u043a\u0430 \u043f\u0440\u0438 \u043e\u0442\u043f\u0440\u0430\u0432\u043a\u0435. \u041f\u043e\u043f\u0440\u043e\u0431\u0443\u0439\u0442\u0435 \u043f\u043e\u0437\u0436\u0435.',
    nameField: script.getAttribute('data-name-field') || 'name',
    phoneField: script.getAttribute('data-phone-field') || 'phone,tel,telephone',
  };

  function getUTM() {
    var params = new URLSearchParams(window.location.search);
    return {
      utm_source: params.get('utm_source') || '',
      utm_medium: params.get('utm_medium') || '',
      utm_campaign: params.get('utm_campaign') || '',
      utm_term: params.get('utm_term') || '',
      utm_content: params.get('utm_content') || '',
    };
  }

  function collectFormData(form) {
    var data = { name: '', phone: '', custom_fields: {} };
    var nameFields = config.nameField.split(',').map(function(f) { return f.trim(); });
    var phoneFields = config.phoneField.split(',').map(function(f) { return f.trim(); });

    var inputs = form.querySelectorAll('input, textarea, select');
    inputs.forEach(function(input) {
      var name = (input.name || input.id || '').toLowerCase();
      var value = input.value;
      if (!name || !value) return;

      if (nameFields.some(function(f) { return name.includes(f); })) {
        data.name = value;
      } else if (phoneFields.some(function(f) { return name.includes(f); })) {
        data.phone = value;
      } else if (input.type !== 'submit' && input.type !== 'hidden') {
        data.custom_fields[name] = value;
      }
    });
    return data;
  }

  function submitLead(formData, formElement) {
    var utm = getUTM();
    var formName = formElement.getAttribute('data-form-name')
      || formElement.getAttribute('name')
      || formElement.getAttribute('id')
      || '';
    var payload = {
      project: config.project,
      form_name: formName,
      name: formData.name,
      phone: formData.phone,
      custom_fields: formData.custom_fields,
      utm_source: utm.utm_source,
      utm_medium: utm.utm_medium,
      utm_campaign: utm.utm_campaign,
      utm_term: utm.utm_term,
      utm_content: utm.utm_content,
    };

    return fetch(config.apiUrl, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
  }

  document.addEventListener('DOMContentLoaded', function() {
    var forms = document.querySelectorAll(config.form);
    forms.forEach(function(form) {
      form.addEventListener('submit', function(e) {
        e.preventDefault();
        var formData = collectFormData(form);

        if (!formData.name || !formData.phone) {
          alert(config.errorText);
          return;
        }

        submitLead(formData, form).then(function(response) {
          if (response.ok) {
            var msg = document.createElement('div');
            msg.textContent = config.successText;
            msg.style.cssText = 'padding:12px;background:#10b981;color:white;border-radius:8px;margin-top:12px;text-align:center;font-size:14px;';
            form.appendChild(msg);
            form.reset();
            setTimeout(function() { msg.remove(); }, 5000);
          } else {
            alert(config.errorText);
          }
        }).catch(function() {
          alert(config.errorText);
        });
      });
    });
  });
})();
