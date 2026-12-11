export const load = async ({ fetch }) => {
  let slidetext: string = '';
  const res = await fetch('/web/_example.md');
  if (res.ok) {
    slidetext = await res.text();
  }
  return { slidetext }
}
