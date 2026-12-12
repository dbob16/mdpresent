<script lang="ts">
  import Reveal from 'reveal.js';
  import Markdown from 'reveal.js/plugin/markdown';
  import Notes from 'reveal.js/plugin/notes';
  import Highlight from 'reveal.js/plugin/highlight';
  import 'reveal.js/reveal.css';
  import 'reveal.js/theme/black.css';
  import { onMount } from 'svelte';

  let { children } = $props();

  onMount(() => {
    let deck = new Reveal({ plugins: [Markdown, Notes, Highlight]});
    deck.initialize({
      hash: true
    })
  })
</script>

<div class="reveal">
  <div class="slides">
    <section data-markdown data-separator-vertical="^\r?\n\*\*\*\r?\n$">
      <div data-template>
        {@render children()}
      </div>
    </section>
  </div>
</div>

<style>
  :root {
    --r-main-color: var(--color-green-500);
    --r-heading-color: var(--color-green-500);
  }
</style>
