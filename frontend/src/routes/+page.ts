export const load = async ({ fetch }) => {
  let slidetext: string = '';
  const res = await fetch('/pf/_example.md');
  if (res.ok) {
    slidetext = await res.text();
  }
  return { slidetext }
}
