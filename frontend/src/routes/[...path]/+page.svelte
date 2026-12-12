<script lang="ts">
    import Slides from '#lib/Slides.svelte';

  let pageTitle = $state("MD Present");
  let { data } = $props();
</script>

<svelte:head>
  <title>{pageTitle}</title>
</svelte:head>

<Slides>
  {data.slidetext}
</Slides>
