---
title: "OKF — база знаний в Markdown"
description: "Найдите действующее правило, сверьтесь с источником и узнайте, какие инструкции пересмотреть. Пример открывается в браузере без установки."
home: true
lang: ru
permalink: /ru/
---

<section class="hero">
  <a id="project-knowledge-beside-your-code"></a>
  <div class="frame">
    <div class="intro">
      <div class="eyebrow">Open Knowledge Format <span>0.3</span></div>
      <h1 id="page-top">Знания проекта <em>рядом с кодом</em></h1>
      <p>OKF — открытый формат для правил и решений в Markdown. Команда и агенты могут найти действующее правило и сверить его с источником.</p>
      <div class="hero-actions">
        <a class="primary" href="{{ '/demo/project-ru.html#retry-policy-current' | relative_url }}">Открыть пример <span aria-hidden="true">→</span></a>
        <a class="secondary" href="{{ '/ru/quickstart/' | relative_url }}">Запустить локально</a>
      </div>
      <small>Без установки · Четыре заметки на русском</small>
    </div>
    {% include hero-example.html lang="ru" %}
  </div>
</section>

<section class="paths frame" id="use-cases">
  <div class="path-title">
    <h2 id="next-steps">С чего начать</h2>
    <a href="{{ '/ru/documentation/' | relative_url }}">Все руководства <span aria-hidden="true">→</span></a>
  </div>
  <div class="path-grid">
    <a href="{{ '/ru/toolkit/#setup' | relative_url }}">
      {% include path-icon.html name="folder" %}
      <h3>Подготовить свои документы</h3>
      <p>Посмотрите, как будут выглядеть ваши Markdown-файлы в OKF. Оригиналы останутся на месте.</p>
    </a>
    <a href="{{ '/ru/quickstart/#impact' | relative_url }}">
      {% include path-icon.html name="impact" %}
      <h3>Найти связанные инструкции</h3>
      <p>Требования изменились. Найдите две прямые ссылки на источник и одну косвенную, через правило.</p>
    </a>
    <a href="{{ '/ru/getting-started-mcp/' | relative_url }}">
      {% include path-icon.html name="agent" %}
      <h3>Подключить агента</h3>
      <p>Настройте MCP, задайте вопрос о доставке и проверьте, на какие заметки сослался агент.</p>
    </a>
  </div>
</section>

<section class="format frame">
  <div>
    <h2 id="components">Как устроена база</h2>
    <p>База OKF — обычная папка. В корневом <code>index.md</code> указана версия формата, в заметках — текст, ссылки и сведения об источниках.</p>
    <p>Инструменты для Go, командной строки и MCP читают одни и те же файлы. Команда <code>okf view</code> собирает их в один автономный HTML.</p>
    <a href="{{ '/ru/reference/#versions' | relative_url }}">Формат и версии →</a>
  </div>
  <div>
    <h2 id="validation">Что проверяет OKF</h2>
    <p>Валидатор находит ошибки структуры и ссылок. Сверьте утверждение с первоисточником, прежде чем отмечать его как проверенное.</p>
    <a href="{{ '/demo/knowledge.html#architecture' | relative_url }}">Изучить архитектуру проекта →</a>
    <small>OKF 0.2 · на английском</small>
  </div>
</section>
