---
title: "OKF — a knowledge base in Markdown"
description: "Find the current rule, follow it to the source and see which instructions need review. Open a working example in your browser."
home: true
lang: en
permalink: /
---

<section class="hero">
  <a id="project-knowledge-beside-your-code"></a>
  <div class="frame">
    <div class="intro">
      <div class="eyebrow">Open Knowledge Format <span>0.3</span></div>
      <h1 id="page-top">Project knowledge <em>beside your code</em></h1>
      <p>OKF is an open format for rules and decisions in Markdown. Your team and AI agents can find the current rule and check it against its source.</p>
      <div class="hero-actions">
        <a class="primary" href="{{ '/demo/project-en.html#retry-policy-current' | relative_url }}">Open the demo <span aria-hidden="true">→</span></a>
        <a class="secondary" href="{{ '/quickstart/' | relative_url }}">Run locally</a>
      </div>
      <small>No installation · Four notes in English</small>
    </div>
    {% include hero-example.html lang="en" %}
  </div>
</section>

<section class="paths frame" id="use-cases">
  <div class="path-title">
    <h2 id="next-steps">Where to start</h2>
    <a href="{{ '/documentation/' | relative_url }}">All guides <span aria-hidden="true">→</span></a>
  </div>
  <div class="path-grid">
    <a href="{{ '/toolkit/#setup' | relative_url }}">
      {% include path-icon.html name="folder" %}
      <h3>Bring your documents</h3>
      <p>Preview your Markdown as an OKF bundle and create a separate copy. Keep your originals in place.</p>
    </a>
    <a href="{{ '/quickstart/#impact' | relative_url }}">
      {% include path-icon.html name="impact" %}
      <h3>Review a change</h3>
      <p>See which two rules cite the requirements and which procedure depends on the current rule.</p>
    </a>
    <a href="{{ '/getting-started-mcp/' | relative_url }}">
      {% include path-icon.html name="agent" %}
      <h3>Connect an agent</h3>
      <p>Set up MCP, ask about delivery and check the notes your agent used for the answer.</p>
    </a>
  </div>
</section>

<section class="format frame">
  <div>
    <h2 id="components">What goes into a bundle</h2>
    <p>An OKF bundle is a folder. The root <code>index.md</code> declares the format version. The other Markdown files hold the notes, links and sources.</p>
    <p>The Go packages, CLI and MCP tools read the same files. Use <code>okf view</code> to share them as one offline HTML file.</p>
    <a href="{{ '/reference/#versions' | relative_url }}">Format and versions →</a>
  </div>
  <div>
    <h2 id="validation">What OKF checks</h2>
    <p>Validation catches broken structure and links. Read the cited source before marking a claim as verified.</p>
    <a href="{{ '/demo/knowledge.html#architecture' | relative_url }}">Explore the architecture of OKF in a real bundle →</a>
    <small>OKF 0.2 · English</small>
  </div>
</section>
