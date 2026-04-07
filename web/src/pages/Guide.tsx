export default function Guide() {
  const platformUrl = window.location.origin;

  return (
    <div className="max-w-4xl">
      <h1 className="text-2xl font-bold text-gray-900 mb-2">Инструкции</h1>
      <p className="text-gray-500 mb-8">Пошаговые руководства по работе с платформой</p>

      {/* Оглавление */}
      <div className="bg-white rounded-xl border border-gray-200 p-5 mb-8">
        <h2 className="text-sm font-semibold text-gray-900 mb-3 uppercase tracking-wider">Содержание</h2>
        <ul className="space-y-2 text-sm">
          <li><a href="#deploy" className="text-blue-600 hover:underline">1. Как разместить сайт на платформе</a></li>
          <li><a href="#cli" className="text-blue-600 hover:underline">2. Установка CLI (командной строки)</a></li>
          <li><a href="#leads" className="text-blue-600 hover:underline">3. Как настроить приём заявок с сайта</a></li>
          <li><a href="#domains" className="text-blue-600 hover:underline">4. Привязка своего домена</a></li>
          <li><a href="#env" className="text-blue-600 hover:underline">5. Переменные окружения</a></li>
          <li><a href="#api-keys" className="text-blue-600 hover:underline">6. Создание API-ключа</a></li>
          <li><a href="#analytics" className="text-blue-600 hover:underline">7. Аналитика поведения пользователей</a></li>
        </ul>
      </div>

      {/* === 1. Деплой === */}
      <section id="deploy" className="mb-12">
        <h2 className="text-xl font-bold text-gray-900 mb-4 pb-2 border-b border-gray-200">
          1. Как разместить сайт на платформе
        </h2>

        <div className="space-y-6 text-sm text-gray-700 leading-relaxed">
          <p>
            Платформа позволяет размещать сайты, созданные на{' '}
            <strong>Next.js</strong>. Есть три способа загрузить сайт:
            через командную строку (CLI), через загрузку архива в браузере,
            или через подключение Git-репозитория.
          </p>

          <div className="bg-blue-50 border border-blue-200 rounded-xl p-5">
            <h3 className="font-semibold text-blue-900 mb-3">Способ 1: Через командную строку (рекомендуется)</h3>
            <p className="text-blue-800 mb-4">
              Это самый удобный способ. Вы вводите одну команду — и сайт
              автоматически загружается, собирается и запускается.
            </p>
            <div className="space-y-4">
              <div>
                <p className="font-medium text-blue-900 mb-1">Шаг 1. Установите CLI</p>
                <p className="text-blue-800 mb-2">
                  Подробная инструкция по установке —{' '}
                  <a href="#cli" className="underline">в разделе 2</a>.
                </p>
              </div>
              <div>
                <p className="font-medium text-blue-900 mb-1">Шаг 2. Создайте проект в платформе</p>
                <p className="text-blue-800 mb-2">
                  Нажмите кнопку <strong>«New Project»</strong> на главной странице.
                  Введите название (латинскими буквами, без пробелов, например: <code className="bg-blue-100 px-1.5 py-0.5 rounded">my-site</code>).
                </p>
              </div>
              <div>
                <p className="font-medium text-blue-900 mb-1">Шаг 3. Откройте терминал и перейдите в папку проекта</p>
                <CodeBlock>cd путь/к/вашему/проекту</CodeBlock>
                <p className="text-blue-800 mt-1">
                  Например: <code className="bg-blue-100 px-1.5 py-0.5 rounded">cd ~/Documents/my-site</code>
                </p>
              </div>
              <div>
                <p className="font-medium text-blue-900 mb-1">Шаг 4. Запустите деплой</p>
                <CodeBlock>nji deploy --project my-site</CodeBlock>
                <p className="text-blue-800 mt-1">
                  Замените <code className="bg-blue-100 px-1.5 py-0.5 rounded">my-site</code> на название вашего проекта.
                  Программа сама упакует файлы, загрузит их на сервер, соберёт и запустит сайт.
                </p>
              </div>
              <div>
                <p className="font-medium text-blue-900 mb-1">Шаг 5. Подождите завершения</p>
                <p className="text-blue-800">
                  Сборка обычно занимает 1–3 минуты. После этого сайт будет доступен
                  по адресу <strong>название-проекта.lp.ag-media.ru</strong>
                </p>
              </div>
            </div>
          </div>

          <div className="bg-gray-50 border border-gray-200 rounded-xl p-5">
            <h3 className="font-semibold text-gray-900 mb-3">Способ 2: Загрузка архива через браузер</h3>
            <div className="space-y-3">
              <p>Если вы не хотите использовать командную строку, можно загрузить архив с файлами проекта через браузер.</p>
              <ol className="list-decimal list-inside space-y-2 text-gray-700">
                <li>Упакуйте папку проекта в архив формата <strong>.zip</strong> или <strong>.tar.gz</strong></li>
                <li>
                  <strong>Важно:</strong> не включайте в архив папку <code className="bg-gray-200 px-1.5 py-0.5 rounded">node_modules</code> —
                  она будет создана автоматически на сервере
                </li>
                <li>Откройте проект на платформе → вкладка <strong>«Deployments»</strong></li>
                <li>Нажмите <strong>«Choose file»</strong>, выберите архив</li>
                <li>Нажмите <strong>«Upload & Deploy»</strong></li>
                <li>Дождитесь завершения сборки (1–3 минуты)</li>
              </ol>
            </div>
          </div>

          <div className="bg-gray-50 border border-gray-200 rounded-xl p-5">
            <h3 className="font-semibold text-gray-900 mb-3">Способ 3: Деплой из Docker-образа</h3>
            <p className="mb-3">Если у вас уже есть готовый Docker-образ с сайтом:</p>
            <ol className="list-decimal list-inside space-y-2 text-gray-700">
              <li>Откройте проект → вкладка <strong>«Deployments»</strong></li>
              <li>В поле <strong>«Docker image»</strong> введите название образа (например: <code className="bg-gray-200 px-1.5 py-0.5 rounded">myregistry/my-site:latest</code>)</li>
              <li>Нажмите <strong>«Deploy Image»</strong></li>
            </ol>
          </div>
        </div>
      </section>

      {/* === 2. CLI === */}
      <section id="cli" className="mb-12">
        <h2 className="text-xl font-bold text-gray-900 mb-4 pb-2 border-b border-gray-200">
          2. Установка CLI (командной строки)
        </h2>

        <div className="space-y-6 text-sm text-gray-700 leading-relaxed">
          <p>
            CLI (Command Line Interface) — это программа для управления платформой из терминала.
            С её помощью можно деплоить сайты, смотреть логи и управлять проектами одной командой.
          </p>

          <div className="bg-amber-50 border border-amber-200 rounded-xl p-5">
            <h3 className="font-semibold text-amber-900 mb-2">Что такое терминал?</h3>
            <p className="text-amber-800">
              <strong>macOS:</strong> откройте программу <strong>«Терминал»</strong> (найдите через Spotlight: ⌘+Пробел → введите «Terminal»).<br />
              <strong>Windows:</strong> откройте <strong>«PowerShell»</strong> или <strong>«Командная строка»</strong> (нажмите Win+R → введите «cmd»).<br />
              <strong>Linux:</strong> откройте приложение <strong>«Terminal»</strong>.
            </p>
          </div>

          <div>
            <h3 className="font-semibold text-gray-900 mb-3">Установка на macOS</h3>
            <ol className="list-decimal list-inside space-y-3">
              <li>
                Убедитесь, что установлен <strong>Go</strong>. Откройте терминал и введите:
                <CodeBlock>go version</CodeBlock>
                Если видите ошибку «command not found», установите Go:
                <CodeBlock>brew install go</CodeBlock>
                Если нет Homebrew — установите его:{' '}
                <a href="https://brew.sh" target="_blank" rel="noopener noreferrer" className="text-blue-600 underline">brew.sh</a>
              </li>
              <li>
                Установите CLI:
                <CodeBlock>{`go install ${platformUrl.replace('https://', '').replace('http://', '')}/cmd/cli@latest`}</CodeBlock>
                Или если у вас есть исходный код проекта:
                <CodeBlock>{`cd путь/к/next_js_infra\ngo build -o /usr/local/bin/nji ./cmd/cli`}</CodeBlock>
              </li>
              <li>
                Проверьте установку:
                <CodeBlock>nji --help</CodeBlock>
              </li>
            </ol>
          </div>

          <div>
            <h3 className="font-semibold text-gray-900 mb-3">Авторизация</h3>
            <p className="mb-3">
              Перед использованием нужно авторизоваться. Для этого понадобится API-ключ
              (как его создать — <a href="#api-keys" className="text-blue-600 underline">в разделе 6</a>).
            </p>
            <ol className="list-decimal list-inside space-y-3">
              <li>
                Введите команду:
                <CodeBlock>{`nji login ${platformUrl}`}</CodeBlock>
              </li>
              <li>Программа попросит ввести API-ключ. Вставьте его и нажмите Enter.</li>
              <li>
                Если всё верно, вы увидите сообщение об успешном подключении. Теперь можно использовать все команды.
              </li>
            </ol>
          </div>

          <div>
            <h3 className="font-semibold text-gray-900 mb-3">Основные команды</h3>
            <div className="bg-gray-50 rounded-xl border border-gray-200 overflow-hidden">
              <table className="min-w-full text-sm">
                <thead className="bg-gray-100">
                  <tr>
                    <th className="px-4 py-2 text-left font-medium text-gray-600">Команда</th>
                    <th className="px-4 py-2 text-left font-medium text-gray-600">Что делает</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-gray-200">
                  <CmdRow cmd="nji projects list" desc="Показать все проекты" />
                  <CmdRow cmd="nji deploy --project НАЗВАНИЕ" desc="Загрузить и запустить сайт" />
                  <CmdRow cmd="nji logs НАЗВАНИЕ" desc="Посмотреть логи сайта" />
                  <CmdRow cmd="nji logs НАЗВАНИЕ --follow" desc="Логи в реальном времени" />
                  <CmdRow cmd="nji status НАЗВАНИЕ" desc="Состояние сайта (CPU, память)" />
                  <CmdRow cmd="nji env list НАЗВАНИЕ" desc="Переменные окружения" />
                  <CmdRow cmd="nji env set НАЗВАНИЕ KEY=VALUE" desc="Установить переменную" />
                  <CmdRow cmd="nji rollback НАЗВАНИЕ" desc="Откатить к предыдущей версии" />
                </tbody>
              </table>
            </div>
            <p className="mt-2 text-gray-500 text-xs">
              Замените <strong>НАЗВАНИЕ</strong> на имя вашего проекта (например: <code>my-site</code>).
            </p>
          </div>
        </div>
      </section>

      {/* === 3. Заявки === */}
      <section id="leads" className="mb-12">
        <h2 className="text-xl font-bold text-gray-900 mb-4 pb-2 border-b border-gray-200">
          3. Как настроить приём заявок с сайта
        </h2>

        <div className="space-y-6 text-sm text-gray-700 leading-relaxed">
          <p>
            Если на вашем сайте есть <strong>форма обратной связи</strong> (имя, телефон, и т.д.),
            вы можете настроить автоматический сбор заявок в платформу. Все заявки будут
            сохраняться и доступны для просмотра на вкладке <strong>«Leads»</strong> в проекте.
          </p>

          <div className="bg-green-50 border border-green-200 rounded-xl p-5">
            <h3 className="font-semibold text-green-900 mb-3">Быстрая настройка (2 минуты)</h3>
            <p className="text-green-800 mb-4">
              Вам нужно добавить <strong>одну строчку кода</strong> на ваш сайт.
              Всю остальную работу скрипт сделает автоматически: перехватит отправку формы,
              соберёт данные, определит UTM-метки из ссылки и отправит заявку на платформу.
            </p>

            <div className="space-y-4">
              <div>
                <p className="font-medium text-green-900 mb-1">Шаг 1. Узнайте название проекта</p>
                <p className="text-green-800">
                  Откройте ваш проект на платформе. Под заголовком проекта вы увидите его
                  системное название серым шрифтом (например: <code className="bg-green-100 px-1.5 py-0.5 rounded">my-site</code>).
                  Запомните или скопируйте его — оно понадобится на шаге 3.
                </p>
              </div>

              <div>
                <p className="font-medium text-green-900 mb-1">Шаг 2. Найдите CSS-селектор вашей формы</p>
                <p className="text-green-800 mb-2">
                  Откройте HTML-код вашего сайта (файл с расширением <code className="bg-green-100 px-1.5 py-0.5 rounded">.html</code> или
                  компонент React) и найдите тег <code className="bg-green-100 px-1.5 py-0.5 rounded">&lt;form&gt;</code>.
                  Посмотрите, есть ли у него атрибут <strong>id</strong>. Например:
                </p>
                <CodeBlock lang="html">{`<form id="contact-form">
  <input name="name" placeholder="Ваше имя" />
  <input name="phone" placeholder="Телефон" />
  <input name="email" placeholder="Email" />
  <button type="submit">Отправить заявку</button>
</form>`}</CodeBlock>
                <p className="text-green-800 mt-2">
                  Здесь <code className="bg-green-100 px-1.5 py-0.5 rounded">id="contact-form"</code>,
                  значит CSS-селектор: <code className="bg-green-100 px-1.5 py-0.5 rounded font-semibold">#contact-form</code>
                </p>
                <p className="text-green-800 mt-1">
                  Если у формы нет id, но есть class (например <code className="bg-green-100 px-1.5 py-0.5 rounded">class="feedback-form"</code>),
                  то селектор: <code className="bg-green-100 px-1.5 py-0.5 rounded font-semibold">.feedback-form</code>
                </p>
                <p className="text-green-800 mt-1">
                  Если форма на странице одна и у неё нет ни id, ни class — можно просто указать <code className="bg-green-100 px-1.5 py-0.5 rounded font-semibold">form</code>
                </p>
              </div>

              <div>
                <p className="font-medium text-green-900 mb-1">Шаг 3. Вставьте скрипт на сайт</p>
                <p className="text-green-800 mb-2">
                  Добавьте следующий код в HTML вашего сайта — <strong>перед закрывающим тегом</strong>{' '}
                  <code className="bg-green-100 px-1.5 py-0.5 rounded">&lt;/body&gt;</code>.
                  Замените значения в кавычках на ваши:
                </p>
                <CodeBlock lang="html">{`<script src="${platformUrl}/sdk/leads.js"
  data-project="НАЗВАНИЕ_ПРОЕКТА"
  data-form="#СЕЛЕКТОР_ФОРМЫ">
</script>`}</CodeBlock>
              </div>

              <div>
                <p className="font-medium text-green-900 mb-1">Готовый пример</p>
                <p className="text-green-800 mb-2">
                  Для проекта <strong>my-site</strong> с формой <strong>#contact-form</strong>:
                </p>
                <CodeBlock lang="html">{`<script src="${platformUrl}/sdk/leads.js"
  data-project="my-site"
  data-form="#contact-form">
</script>`}</CodeBlock>
              </div>

              <div>
                <p className="font-medium text-green-900 mb-1">Шаг 4. Проверьте работу</p>
                <p className="text-green-800">
                  Откройте ваш сайт в браузере, заполните форму и нажмите кнопку отправки.
                  Если всё настроено правильно, вы увидите зелёное сообщение <strong>«Заявка отправлена!»</strong>.
                  Затем откройте платформу → ваш проект → вкладка <strong>«Leads»</strong> — заявка должна появиться в списке.
                </p>
              </div>
            </div>
          </div>

          {/* Несколько форм */}
          <div className="bg-purple-50 border border-purple-200 rounded-xl p-5">
            <h3 className="font-semibold text-purple-900 mb-3">Несколько форм на одном сайте</h3>
            <p className="text-purple-800 mb-3">
              Если на вашем сайте <strong>несколько форм</strong> (например, форма заказа звонка в шапке
              и форма заявки внизу страницы), платформа автоматически определит, с какой именно
              формы пришла заявка. Для этого:
            </p>

            <div className="space-y-3 text-purple-800">
              <p>
                <strong>Вариант 1 (рекомендуется):</strong> Добавьте атрибут <code className="bg-purple-100 px-1.5 py-0.5 rounded">data-form-name</code> на каждую форму:
              </p>
              <CodeBlock lang="html">{`<form id="callback-form" data-form-name="Заказ звонка">
  ...
</form>

<form id="order-form" data-form-name="Форма заказа">
  ...
</form>`}</CodeBlock>

              <p>
                <strong>Вариант 2:</strong> Если у форм есть разные <code className="bg-purple-100 px-1.5 py-0.5 rounded">id</code> или{' '}
                <code className="bg-purple-100 px-1.5 py-0.5 rounded">name</code> — скрипт автоматически
                использует их как название формы. То есть если у формы <code className="bg-purple-100 px-1.5 py-0.5 rounded">id="callback"</code>,
                в заявке будет указано <strong>«callback»</strong>.
              </p>

              <p>
                Чтобы скрипт работал со всеми формами на странице, укажите общий селектор:
              </p>
              <CodeBlock lang="html">{`<script src="${platformUrl}/sdk/leads.js"
  data-project="my-site"
  data-form="form">
</script>`}</CodeBlock>
              <p>
                Селектор <code className="bg-purple-100 px-1.5 py-0.5 rounded">form</code> подключит скрипт
                ко <strong>всем</strong> формам на странице. Каждая заявка будет содержать название
                формы, с которой она была отправлена.
              </p>
            </div>
          </div>

          {/* Как определяются поля */}
          <div className="bg-gray-50 border border-gray-200 rounded-xl p-5">
            <h3 className="font-semibold text-gray-900 mb-3">Как скрипт определяет поля формы</h3>
            <p className="mb-3">
              Скрипт смотрит на атрибут <code className="bg-gray-200 px-1.5 py-0.5 rounded">name</code> каждого
              поля формы и автоматически определяет, что есть что:
            </p>
            <div className="bg-white rounded-lg border border-gray-200 overflow-hidden">
              <table className="min-w-full text-sm">
                <thead className="bg-gray-50">
                  <tr>
                    <th className="px-4 py-2 text-left font-medium text-gray-600">Поле</th>
                    <th className="px-4 py-2 text-left font-medium text-gray-600">Как определяется</th>
                    <th className="px-4 py-2 text-left font-medium text-gray-600">Пример HTML</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-gray-200">
                  <tr>
                    <td className="px-4 py-2 font-semibold">Имя</td>
                    <td className="px-4 py-2">name содержит <code className="bg-gray-100 px-1 rounded">name</code></td>
                    <td className="px-4 py-2 font-mono text-xs">{`<input name="name" />`}</td>
                  </tr>
                  <tr>
                    <td className="px-4 py-2 font-semibold">Телефон</td>
                    <td className="px-4 py-2">name содержит <code className="bg-gray-100 px-1 rounded">phone</code>, <code className="bg-gray-100 px-1 rounded">tel</code> или <code className="bg-gray-100 px-1 rounded">telephone</code></td>
                    <td className="px-4 py-2 font-mono text-xs">{`<input name="phone" />`}</td>
                  </tr>
                  <tr>
                    <td className="px-4 py-2 font-semibold">Всё остальное</td>
                    <td className="px-4 py-2">Сохраняется в дополнительных полях</td>
                    <td className="px-4 py-2 font-mono text-xs">{`<input name="email" />`}</td>
                  </tr>
                </tbody>
              </table>
            </div>
            <p className="mt-3 text-gray-500">
              Если у ваших полей нестандартные названия (например, <code className="bg-gray-100 px-1 rounded">fio</code> вместо <code className="bg-gray-100 px-1 rounded">name</code>),
              вы можете указать их через атрибуты скрипта — см. таблицу настроек ниже.
            </p>
          </div>

          {/* UTM */}
          <div className="bg-gray-50 border border-gray-200 rounded-xl p-5">
            <h3 className="font-semibold text-gray-900 mb-3">UTM-метки (отслеживание рекламы)</h3>
            <p className="mb-3">
              Если посетитель пришёл на сайт по рекламной ссылке с UTM-метками, например:
            </p>
            <CodeBlock>{`https://my-site.ru/?utm_source=yandex&utm_medium=cpc&utm_campaign=весенняя_акция`}</CodeBlock>
            <p className="mt-3">
              Скрипт <strong>автоматически</strong> сохранит эти метки вместе с заявкой.
              Вам не нужно ничего дополнительно настраивать. В админке вы увидите, откуда пришёл
              каждый клиент: из Яндекс.Директ, Google Ads, ВКонтакте и т.д.
            </p>
            <p className="mt-2 text-gray-500">
              Поддерживаемые метки: <code className="bg-gray-100 px-1 rounded">utm_source</code>,{' '}
              <code className="bg-gray-100 px-1 rounded">utm_medium</code>,{' '}
              <code className="bg-gray-100 px-1 rounded">utm_campaign</code>,{' '}
              <code className="bg-gray-100 px-1 rounded">utm_term</code>,{' '}
              <code className="bg-gray-100 px-1 rounded">utm_content</code>
            </p>
          </div>

          {/* Настройки скрипта */}
          <div className="bg-gray-50 border border-gray-200 rounded-xl p-5">
            <h3 className="font-semibold text-gray-900 mb-3">Все настройки скрипта</h3>
            <p className="mb-3">
              Настройки указываются как <code className="bg-gray-200 px-1 rounded">data-</code> атрибуты
              на теге <code className="bg-gray-200 px-1 rounded">&lt;script&gt;</code>:
            </p>
            <div className="overflow-x-auto">
              <table className="min-w-full text-sm">
                <thead className="bg-gray-100">
                  <tr>
                    <th className="px-3 py-2 text-left font-medium text-gray-600">Атрибут</th>
                    <th className="px-3 py-2 text-left font-medium text-gray-600">Описание</th>
                    <th className="px-3 py-2 text-left font-medium text-gray-600">По умолчанию</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-gray-200">
                  <tr>
                    <td className="px-3 py-2 font-mono text-xs">data-project</td>
                    <td className="px-3 py-2">Название проекта на платформе</td>
                    <td className="px-3 py-2 text-red-500 text-xs font-semibold">обязательный</td>
                  </tr>
                  <tr>
                    <td className="px-3 py-2 font-mono text-xs">data-form</td>
                    <td className="px-3 py-2">CSS-селектор формы. Можно указать <code className="bg-gray-100 px-1 rounded">form</code> для всех форм на странице</td>
                    <td className="px-3 py-2 font-mono text-xs">form</td>
                  </tr>
                  <tr>
                    <td className="px-3 py-2 font-mono text-xs">data-success-text</td>
                    <td className="px-3 py-2">Текст, который увидит пользователь после успешной отправки</td>
                    <td className="px-3 py-2 text-xs">Заявка отправлена!</td>
                  </tr>
                  <tr>
                    <td className="px-3 py-2 font-mono text-xs">data-error-text</td>
                    <td className="px-3 py-2">Текст при ошибке отправки</td>
                    <td className="px-3 py-2 text-xs">Ошибка при отправке...</td>
                  </tr>
                  <tr>
                    <td className="px-3 py-2 font-mono text-xs">data-name-field</td>
                    <td className="px-3 py-2">Название поля с именем (если отличается от стандартного)</td>
                    <td className="px-3 py-2 font-mono text-xs">name</td>
                  </tr>
                  <tr>
                    <td className="px-3 py-2 font-mono text-xs">data-phone-field</td>
                    <td className="px-3 py-2">Название поля с телефоном (можно через запятую)</td>
                    <td className="px-3 py-2 font-mono text-xs">phone,tel,telephone</td>
                  </tr>
                </tbody>
              </table>
            </div>
            <p className="mt-3 text-gray-500">
              Пример с нестандартными полями:
            </p>
            <CodeBlock lang="html">{`<script src="${platformUrl}/sdk/leads.js"
  data-project="my-site"
  data-form="#order-form"
  data-name-field="fio,fullname,client_name"
  data-phone-field="mobile,phone_number"
  data-success-text="Спасибо! Мы свяжемся с вами в ближайшее время.">
</script>`}</CodeBlock>
          </div>

          {/* Просмотр */}
          <div className="bg-gray-50 border border-gray-200 rounded-xl p-5">
            <h3 className="font-semibold text-gray-900 mb-3">Просмотр и управление заявками</h3>
            <ol className="list-decimal list-inside space-y-2">
              <li>Откройте проект на платформе</li>
              <li>Перейдите на вкладку <strong>«Leads»</strong> — число в скобках показывает общее количество заявок</li>
              <li>В таблице видны основные данные: имя, телефон, название формы, UTM-источник, дата</li>
              <li><strong>Нажмите на строку</strong>, чтобы раскрыть подробности — все дополнительные поля (email, комментарий и т.д.) и полный набор UTM-меток</li>
              <li>Используйте <strong>фильтр по датам</strong> вверху таблицы, чтобы найти заявки за нужный период</li>
              <li>Нажмите <strong>«Export CSV»</strong>, чтобы скачать заявки в файл, который можно открыть в Excel или Google Sheets</li>
              <li>Кнопка <strong>«Delete»</strong> удаляет отдельную заявку (действие необратимо)</li>
            </ol>
          </div>

          {/* FAQ */}
          <div className="bg-amber-50 border border-amber-200 rounded-xl p-5">
            <h3 className="font-semibold text-amber-900 mb-3">Частые вопросы</h3>
            <div className="space-y-4 text-amber-800">
              <div>
                <p className="font-medium">Заявка не отправляется, появляется ошибка</p>
                <p>Проверьте, правильно ли указано название проекта в <code className="bg-amber-100 px-1 rounded">data-project</code> и существует ли такой проект на платформе.</p>
              </div>
              <div>
                <p className="font-medium">Форма отправляется, но заявка не появляется в админке</p>
                <p>Убедитесь, что CSS-селектор в <code className="bg-amber-100 px-1 rounded">data-form</code> правильный. Откройте консоль браузера (F12 → Console) — там могут быть ошибки.</p>
              </div>
              <div>
                <p className="font-medium">Имя или телефон не заполняются</p>
                <p>Скрипт ищет поля по атрибуту <code className="bg-amber-100 px-1 rounded">name</code>. Убедитесь, что у полей формы есть этот атрибут. Если поле называется нестандартно — укажите его через <code className="bg-amber-100 px-1 rounded">data-name-field</code> или <code className="bg-amber-100 px-1 rounded">data-phone-field</code>.</p>
              </div>
              <div>
                <p className="font-medium">Можно ли использовать скрипт на сайте, который не размещён на платформе?</p>
                <p><strong>Да!</strong> Скрипт работает на любом сайте — он просто отправляет данные на платформу. Сайт может быть на любом хостинге.</p>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* === 4. Домены === */}
      <section id="domains" className="mb-12">
        <h2 className="text-xl font-bold text-gray-900 mb-4 pb-2 border-b border-gray-200">
          4. Привязка своего домена
        </h2>

        <div className="space-y-4 text-sm text-gray-700 leading-relaxed">
          <p>
            Каждый проект автоматически получает технический адрес вида{' '}
            <code className="bg-gray-100 px-1.5 py-0.5 rounded">название.lp.ag-media.ru</code>.
            Но вы можете привязать свой домен (например, <code className="bg-gray-100 px-1.5 py-0.5 rounded">mysite.com</code>).
          </p>

          <ol className="list-decimal list-inside space-y-3">
            <li>
              <strong>Настройте DNS.</strong> В панели управления вашим доменом создайте запись:
              <div className="my-2 bg-gray-50 border border-gray-200 rounded-lg p-3 font-mono text-xs">
                Тип: <strong>A</strong> | Имя: <strong>@</strong> (или ваш поддомен) | Значение: <strong>213.165.209.49</strong>
              </div>
            </li>
            <li>
              <strong>Добавьте домен в проекте.</strong> Откройте проект → вкладка <strong>«Domains»</strong> → введите домен → нажмите <strong>«Add Domain»</strong>.
            </li>
            <li>
              <strong>Подождите.</strong> SSL-сертификат выпускается автоматически (обычно 1–2 минуты).
              После этого сайт будет доступен по <strong>https://ваш-домен</strong>.
            </li>
          </ol>

          <div className="bg-amber-50 border border-amber-200 rounded-xl p-4">
            <p className="text-amber-800 text-sm">
              <strong>Важно:</strong> после настройки DNS изменения могут вступить в силу через 5–30 минут
              (иногда до 24 часов). Если сайт не открывается сразу — подождите.
            </p>
          </div>
        </div>
      </section>

      {/* === 5. Env vars === */}
      <section id="env" className="mb-12">
        <h2 className="text-xl font-bold text-gray-900 mb-4 pb-2 border-b border-gray-200">
          5. Переменные окружения
        </h2>

        <div className="space-y-4 text-sm text-gray-700 leading-relaxed">
          <p>
            Переменные окружения — это настройки, которые ваш сайт может использовать
            (например, ключи для внешних сервисов, URL базы данных и т.д.).
            Они <strong>шифруются</strong> и хранятся в безопасности.
          </p>

          <ol className="list-decimal list-inside space-y-2">
            <li>Откройте проект → вкладка <strong>«Environment»</strong></li>
            <li>Введите <strong>Key</strong> (название переменной, например: <code className="bg-gray-100 px-1 rounded">API_KEY</code>)</li>
            <li>Введите <strong>Value</strong> (значение)</li>
            <li>Нажмите <strong>«Save»</strong></li>
            <li><strong>Сделайте повторный деплой</strong> — переменные применяются при запуске сайта</li>
          </ol>

          <p className="text-gray-500">
            В коде сайта переменные доступны как <code className="bg-gray-100 px-1 rounded">process.env.НАЗВАНИЕ</code>
          </p>
        </div>
      </section>

      {/* === 6. API ключи === */}
      <section id="api-keys" className="mb-12">
        <h2 className="text-xl font-bold text-gray-900 mb-4 pb-2 border-b border-gray-200">
          6. Создание API-ключа
        </h2>

        <div className="space-y-4 text-sm text-gray-700 leading-relaxed">
          <p>
            API-ключ нужен для авторизации в CLI (командной строке). Без него CLI не сможет
            подключиться к платформе.
          </p>

          <ol className="list-decimal list-inside space-y-2">
            <li>Перейдите в <a href="/settings" className="text-blue-600 underline">Settings</a></li>
            <li>В разделе <strong>«Create API Key»</strong> введите название (например: <code className="bg-gray-100 px-1 rounded">Мой ноутбук</code>)</li>
            <li>Нажмите <strong>«Create Key»</strong></li>
            <li>
              Появится ключ вида <code className="bg-gray-100 px-1 rounded">njikey_abc123...</code> —{' '}
              <strong className="text-red-600">скопируйте его сразу!</strong> Он показывается только один раз.
            </li>
          </ol>

          <div className="bg-red-50 border border-red-200 rounded-xl p-4">
            <p className="text-red-800 text-sm">
              <strong>Внимание:</strong> после закрытия окна ключ нельзя будет увидеть повторно.
              Если вы потеряли ключ — удалите старый и создайте новый.
            </p>
          </div>
        </div>
      </section>

      {/* === 7. Аналитика === */}
      <section id="analytics" className="mb-12">
        <h2 className="text-xl font-bold text-gray-900 mb-4 pb-2 border-b border-gray-200">
          7. Аналитика поведения пользователей
        </h2>

        <div className="space-y-6 text-sm text-gray-700 leading-relaxed">
          <p>
            Платформа может автоматически отслеживать, <strong>как посетители ведут себя</strong> на вашем сайте:
            что они смотрят, куда кликают, до какого места прокручивают страницу и где уходят.
            Эти данные помогут понять, что на сайте работает хорошо, а что мешает посетителям
            оставить заявку.
          </p>

          <div className="bg-indigo-50 border border-indigo-200 rounded-xl p-5">
            <h3 className="font-semibold text-indigo-900 mb-2">Что отслеживается автоматически</h3>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-3 text-indigo-800">
              <div className="flex items-start gap-2">
                <span className="text-indigo-500 mt-0.5">●</span>
                <span><strong>Просмотр страницы</strong> — когда посетитель заходит на сайт</span>
              </div>
              <div className="flex items-start gap-2">
                <span className="text-indigo-500 mt-0.5">●</span>
                <span><strong>Прокрутка</strong> — как далеко пользователь прокрутил страницу (25%, 50%, 75%, 100%)</span>
              </div>
              <div className="flex items-start gap-2">
                <span className="text-indigo-500 mt-0.5">●</span>
                <span><strong>Клики</strong> — по каким кнопкам и ссылкам кликают</span>
              </div>
              <div className="flex items-start gap-2">
                <span className="text-indigo-500 mt-0.5">●</span>
                <span><strong>Наведение курсора</strong> — на какие элементы наводят мышь (интерес)</span>
              </div>
              <div className="flex items-start gap-2">
                <span className="text-indigo-500 mt-0.5">●</span>
                <span><strong>Просмотр секций</strong> — какие блоки страницы пользователь реально видит и сколько времени</span>
              </div>
              <div className="flex items-start gap-2">
                <span className="text-indigo-500 mt-0.5">●</span>
                <span><strong>Заполнение форм</strong> — какие поля начинают заполнять</span>
              </div>
              <div className="flex items-start gap-2">
                <span className="text-indigo-500 mt-0.5">●</span>
                <span><strong>Rage clicks</strong> — быстрые повторные клики (признак раздражения)</span>
              </div>
              <div className="flex items-start gap-2">
                <span className="text-indigo-500 mt-0.5">●</span>
                <span><strong>Время на странице</strong> — сколько времени провёл посетитель</span>
              </div>
            </div>
          </div>

          {/* Подключение */}
          <div className="bg-green-50 border border-green-200 rounded-xl p-5">
            <h3 className="font-semibold text-green-900 mb-3">Подключение за 1 минуту</h3>
            <p className="text-green-800 mb-4">
              Добавьте <strong>одну строчку кода</strong> на ваш сайт — и аналитика начнёт собираться автоматически.
              Никакой дополнительной настройки не нужно.
            </p>

            <div className="space-y-4">
              <div>
                <p className="font-medium text-green-900 mb-1">Шаг 1. Узнайте название проекта</p>
                <p className="text-green-800">
                  Откройте проект на платформе. Под заголовком вы увидите системное
                  название (например: <code className="bg-green-100 px-1.5 py-0.5 rounded">my-site</code>).
                </p>
              </div>

              <div>
                <p className="font-medium text-green-900 mb-1">Шаг 2. Вставьте скрипт на сайт</p>
                <p className="text-green-800 mb-2">
                  Добавьте этот код <strong>перед закрывающим тегом</strong>{' '}
                  <code className="bg-green-100 px-1.5 py-0.5 rounded">&lt;/body&gt;</code> на вашем сайте:
                </p>
                <CodeBlock lang="html">{`<script src="${platformUrl}/sdk/analytics.js"
  data-project="НАЗВАНИЕ_ПРОЕКТА">
</script>`}</CodeBlock>
              </div>

              <div>
                <p className="font-medium text-green-900 mb-1">Готовый пример для проекта «my-site»:</p>
                <CodeBlock lang="html">{`<script src="${platformUrl}/sdk/analytics.js"
  data-project="my-site">
</script>`}</CodeBlock>
              </div>

              <div>
                <p className="font-medium text-green-900 mb-1">Шаг 3. Готово!</p>
                <p className="text-green-800">
                  Данные начнут поступать сразу после того, как первый посетитель откроет сайт.
                  Посмотреть аналитику можно на вкладке <strong>«Analytics»</strong> в проекте.
                </p>
              </div>
            </div>
          </div>

          {/* Совместно с заявками */}
          <div className="bg-purple-50 border border-purple-200 rounded-xl p-5">
            <h3 className="font-semibold text-purple-900 mb-3">Можно использовать вместе с заявками</h3>
            <p className="text-purple-800 mb-3">
              Скрипт аналитики и скрипт заявок — это <strong>два отдельных модуля</strong>,
              которые не мешают друг другу. Вы можете подключить оба сразу:
            </p>
            <CodeBlock lang="html">{`<!-- Аналитика -->
<script src="${platformUrl}/sdk/analytics.js"
  data-project="my-site">
</script>

<!-- Сбор заявок -->
<script src="${platformUrl}/sdk/leads.js"
  data-project="my-site"
  data-form="#contact-form">
</script>`}</CodeBlock>
            <p className="text-purple-800 mt-3">
              Когда посетитель отправит форму, в аналитике автоматически зафиксируется
              событие <strong>«form_submit»</strong>, а заявка сохранится на вкладке <strong>«Leads»</strong>.
            </p>
          </div>

          {/* Как работают сессии */}
          <div className="bg-gray-50 border border-gray-200 rounded-xl p-5">
            <h3 className="font-semibold text-gray-900 mb-3">Как работают сессии</h3>
            <p className="mb-3">
              Каждый визит посетителя на сайт — это <strong>сессия</strong>.
              Система автоматически присваивает каждому посетителю уникальный идентификатор
              и группирует его действия в одну сессию.
            </p>
            <div className="bg-white rounded-lg border border-gray-200 overflow-hidden">
              <table className="min-w-full text-sm">
                <thead className="bg-gray-50">
                  <tr>
                    <th className="px-4 py-2 text-left font-medium text-gray-600">Показатель</th>
                    <th className="px-4 py-2 text-left font-medium text-gray-600">Что значит</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-gray-200">
                  <tr>
                    <td className="px-4 py-2 font-semibold">Время на странице</td>
                    <td className="px-4 py-2">Сколько секунд посетитель провёл на сайте</td>
                  </tr>
                  <tr>
                    <td className="px-4 py-2 font-semibold">Глубина прокрутки</td>
                    <td className="px-4 py-2">До какого процента страницы докрутил (0–100%)</td>
                  </tr>
                  <tr>
                    <td className="px-4 py-2 font-semibold">Отказ (bounce)</td>
                    <td className="px-4 py-2">Посетитель ушёл, не совершив значимых действий</td>
                  </tr>
                  <tr>
                    <td className="px-4 py-2 font-semibold">Конверсия</td>
                    <td className="px-4 py-2">Посетитель отправил форму (оставил заявку)</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          {/* Привязка к контенту */}
          <div className="bg-gray-50 border border-gray-200 rounded-xl p-5">
            <h3 className="font-semibold text-gray-900 mb-3">Как скрипт понимает структуру страницы</h3>
            <p className="mb-3">
              Скрипт автоматически определяет, с каким элементом взаимодействовал посетитель,
              и записывает:
            </p>
            <ul className="space-y-2 mb-4">
              <li className="flex items-start gap-2">
                <span className="text-gray-400 mt-0.5">●</span>
                <span><strong>CSS-селектор</strong> — уникальный «адрес» элемента на странице (например: <code className="bg-gray-200 px-1 rounded">#hero &gt; .cta-button</code>)</span>
              </li>
              <li className="flex items-start gap-2">
                <span className="text-gray-400 mt-0.5">●</span>
                <span><strong>Текст элемента</strong> — что написано на кнопке или в ссылке (например: «Заказать звонок»)</span>
              </li>
              <li className="flex items-start gap-2">
                <span className="text-gray-400 mt-0.5">●</span>
                <span><strong>Секция</strong> — к какому блоку страницы относится элемент</span>
              </li>
            </ul>
            <p className="mb-2">
              Если вы хотите, чтобы секции вашего сайта имели понятные названия в аналитике (вместо технических
              CSS-селекторов), добавьте атрибут <code className="bg-gray-200 px-1.5 py-0.5 rounded">data-section</code> к блокам:
            </p>
            <CodeBlock lang="html">{`<section data-section="Главный экран">
  <h1>Добро пожаловать!</h1>
  <button>Оставить заявку</button>
</section>

<section data-section="Преимущества">
  ...
</section>

<section data-section="Цены">
  ...
</section>

<section data-section="Форма заявки">
  <form id="contact-form">...</form>
</section>`}</CodeBlock>
            <p className="mt-3 text-gray-500">
              Это <strong>необязательно</strong> — без разметки скрипт будет использовать{' '}
              <code className="bg-gray-100 px-1 rounded">id</code> секций или автоматические CSS-селекторы.
              Но с <code className="bg-gray-100 px-1 rounded">data-section</code> данные будут гораздо понятнее.
            </p>
          </div>

          {/* Просмотр аналитики */}
          <div className="bg-gray-50 border border-gray-200 rounded-xl p-5">
            <h3 className="font-semibold text-gray-900 mb-3">Просмотр аналитики</h3>
            <p className="mb-3">
              Откройте проект → вкладка <strong>«Analytics»</strong>. Внутри четыре раздела:
            </p>
            <div className="space-y-3">
              <div className="bg-white rounded-lg border border-gray-200 p-3">
                <p className="font-semibold text-gray-900">Overview (Обзор)</p>
                <p className="text-gray-600">
                  Основные метрики за выбранный период: количество сессий, просмотров, среднее время,
                  глубина прокрутки, показатель отказов и конверсии. Обновляется каждые 30 секунд.
                </p>
              </div>
              <div className="bg-white rounded-lg border border-gray-200 p-3">
                <p className="font-semibold text-gray-900">Sessions (Сессии)</p>
                <p className="text-gray-600">
                  Список всех визитов. Можно фильтровать по дате, отказам и конверсиям.
                  Нажмите на сессию — увидите полную хронологию действий посетителя:
                  что он смотрел, куда кликал, сколько времени провёл на каждой секции.
                </p>
              </div>
              <div className="bg-white rounded-lg border border-gray-200 p-3">
                <p className="font-semibold text-gray-900">Sections (Секции)</p>
                <p className="text-gray-600">
                  Аналитика по секциям страницы в виде воронки: какой процент посетителей
                  видел каждую секцию, сколько времени провёл и куда кликал. Помогает найти,
                  где посетители «отваливаются».
                </p>
              </div>
              <div className="bg-white rounded-lg border border-gray-200 p-3">
                <p className="font-semibold text-gray-900">Export (Экспорт для AI)</p>
                <p className="text-gray-600">
                  Скачивает все данные в формате JSON, который можно загрузить в ChatGPT или Claude
                  для автоматического анализа. Включает готовый шаблон запроса (промпт) для AI.
                </p>
              </div>
            </div>
          </div>

          {/* AI анализ */}
          <div className="bg-blue-50 border border-blue-200 rounded-xl p-5">
            <h3 className="font-semibold text-blue-900 mb-3">Как получить рекомендации от AI</h3>
            <p className="text-blue-800 mb-4">
              Платформа собирает и структурирует данные. Для анализа и рекомендаций
              вы можете использовать любую AI-систему — ChatGPT, Claude или другую.
            </p>
            <ol className="list-decimal list-inside space-y-3 text-blue-800">
              <li>
                Откройте проект → <strong>Analytics</strong> → <strong>Export</strong>
              </li>
              <li>
                Выберите период (например, последние 7 дней) и нажмите <strong>«Download JSON»</strong>
              </li>
              <li>
                Откройте <a href="https://chat.openai.com" target="_blank" rel="noopener noreferrer" className="underline">ChatGPT</a> или{' '}
                <a href="https://claude.ai" target="_blank" rel="noopener noreferrer" className="underline">Claude</a>
              </li>
              <li>
                Скопируйте <strong>готовый промпт</strong> со страницы Export (кнопка «Скопировать промпт»)
              </li>
              <li>
                Вставьте промпт в чат и прикрепите скачанный JSON-файл
              </li>
              <li>
                AI проанализирует данные и выдаст:
                <ul className="list-disc list-inside ml-4 mt-1 space-y-1">
                  <li>Какие секции работают хорошо, а какие плохо</li>
                  <li>Где посетители уходят (воронка)</li>
                  <li>Точки фрустрации (rage clicks)</li>
                  <li>Конкретные рекомендации по улучшению конверсии</li>
                </ul>
              </li>
            </ol>
          </div>

          {/* Настройки скрипта */}
          <div className="bg-gray-50 border border-gray-200 rounded-xl p-5">
            <h3 className="font-semibold text-gray-900 mb-3">Настройки скрипта аналитики</h3>
            <div className="overflow-x-auto">
              <table className="min-w-full text-sm">
                <thead className="bg-gray-100">
                  <tr>
                    <th className="px-3 py-2 text-left font-medium text-gray-600">Атрибут</th>
                    <th className="px-3 py-2 text-left font-medium text-gray-600">Описание</th>
                    <th className="px-3 py-2 text-left font-medium text-gray-600">По умолчанию</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-gray-200">
                  <tr>
                    <td className="px-3 py-2 font-mono text-xs">data-project</td>
                    <td className="px-3 py-2">Название проекта на платформе</td>
                    <td className="px-3 py-2 text-red-500 text-xs font-semibold">обязательный</td>
                  </tr>
                  <tr>
                    <td className="px-3 py-2 font-mono text-xs">data-batch-interval</td>
                    <td className="px-3 py-2">Как часто отправлять данные (в миллисекундах)</td>
                    <td className="px-3 py-2 font-mono text-xs">5000 (5 сек)</td>
                  </tr>
                  <tr>
                    <td className="px-3 py-2 font-mono text-xs">data-hover-threshold</td>
                    <td className="px-3 py-2">Минимальное время наведения курсора для фиксации (мс)</td>
                    <td className="px-3 py-2 font-mono text-xs">500 (0.5 сек)</td>
                  </tr>
                  <tr>
                    <td className="px-3 py-2 font-mono text-xs">data-debug</td>
                    <td className="px-3 py-2">Режим отладки — выводит события в консоль браузера</td>
                    <td className="px-3 py-2 font-mono text-xs">false</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          {/* UTM */}
          <div className="bg-gray-50 border border-gray-200 rounded-xl p-5">
            <h3 className="font-semibold text-gray-900 mb-3">UTM-метки и источники трафика</h3>
            <p>
              Скрипт аналитики, как и скрипт заявок, автоматически считывает UTM-метки
              из адресной строки. Это позволяет сравнивать поведение посетителей из разных
              рекламных каналов: например, увидеть, что посетители из ВКонтакте прокручивают
              страницу дальше, чем из Яндекс.Директ, но реже оставляют заявку.
            </p>
          </div>

          {/* FAQ */}
          <div className="bg-amber-50 border border-amber-200 rounded-xl p-5">
            <h3 className="font-semibold text-amber-900 mb-3">Частые вопросы</h3>
            <div className="space-y-4 text-amber-800">
              <div>
                <p className="font-medium">Скрипт замедлит мой сайт?</p>
                <p>
                  Нет. Скрипт весит менее 5 КБ, не блокирует загрузку страницы и отправляет
                  данные в фоне. Посетитель ничего не заметит.
                </p>
              </div>
              <div>
                <p className="font-medium">Нужно ли размечать секции вручную?</p>
                <p>
                  Нет, это необязательно. Скрипт автоматически определяет секции по тегам{' '}
                  <code className="bg-amber-100 px-1 rounded">&lt;section&gt;</code> и{' '}
                  <code className="bg-amber-100 px-1 rounded">&lt;article&gt;</code> с{' '}
                  <code className="bg-amber-100 px-1 rounded">id</code>. Но если добавить{' '}
                  <code className="bg-amber-100 px-1 rounded">data-section="Название"</code>,
                  в отчётах будут понятные названия вместо технических.
                </p>
              </div>
              <div>
                <p className="font-medium">Сколько хранятся данные?</p>
                <p>
                  Сырые события хранятся 90 дней. Агрегированные данные (суммарная статистика
                  по дням) хранятся бессрочно.
                </p>
              </div>
              <div>
                <p className="font-medium">Можно ли использовать на сайте, который не размещён на платформе?</p>
                <p>
                  <strong>Да!</strong> Скрипт работает на любом сайте — он просто отправляет данные
                  на платформу. Главное — создать проект на платформе и указать его название.
                </p>
              </div>
              <div>
                <p className="font-medium">Как отладить, если данные не приходят?</p>
                <p>
                  Добавьте <code className="bg-amber-100 px-1 rounded">data-debug="true"</code> к скрипту.
                  Откройте консоль браузера (F12 → Console) — вы увидите все отправляемые события.
                </p>
              </div>
            </div>
          </div>
        </div>
      </section>
    </div>
  );
}

function CodeBlock({ children, lang }: { children: string; lang?: string }) {
  return (
    <pre className="my-2 bg-gray-900 text-gray-100 rounded-lg p-3 overflow-x-auto text-xs leading-relaxed">
      <code>{children}</code>
    </pre>
  );
}

function CmdRow({ cmd, desc }: { cmd: string; desc: string }) {
  return (
    <tr className="hover:bg-gray-50">
      <td className="px-4 py-2 font-mono text-xs whitespace-nowrap">{cmd}</td>
      <td className="px-4 py-2">{desc}</td>
    </tr>
  );
}
