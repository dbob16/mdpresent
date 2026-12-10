export const load = async ({ params, fetch }) => {
  let slidetext: string = '';
  const res = await fetch(('/lf/' + params.path));
  if (res.ok) {
    slidetext = await res.text();
  } else {
    slidetext = 'There was an error getting your slides file.'
  }
  return { slidetext }
}
