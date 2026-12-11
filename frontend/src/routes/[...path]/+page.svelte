<script lang="ts">
  import Reveal from "reveal.js";
  import Markdown from "reveal.js/plugin/markdown";
  import Notes from "reveal.js/plugin/notes";
  import "reveal.js/reveal.css";
  import "reveal.js/theme/black.css";
  import { onMount } from "svelte";

  let pageTitle = $state("MD Present");
  let { data } = $props();

  onMount(() => {
    let deck = new Reveal({ plugins: [Markdown, Notes] });
    deck.initialize({
      hash: true,
    });
  });
</script>

<svelte:head>
  <title>{pageTitle}</title>
</svelte:head>

<div class="reveal">
  <div class="slides">
    <section data-markdown data-separator-vertical="^\r?\n\*\*\*\r?\n$">
      <div data-template>
        {data.slidetext}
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
