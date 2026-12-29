const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)');

export const preferredScrollBehavior = (): ScrollBehavior =>
  reducedMotion.matches ? 'instant' : 'smooth';

// 滚动到顶部
export const scrollToTop = (scrollDuration: number) => {
  if (reducedMotion.matches) {
    window.scrollTo(0, 0);
    return;
  }
  const cosParameter = window.scrollY / 2;
  let scrollCount = 0;
  let oldTimestamp = performance.now();
  function step(newTimestamp: number) {
    scrollCount += Math.PI / (scrollDuration / (newTimestamp - oldTimestamp));
    if (reducedMotion.matches || scrollCount >= Math.PI) {
      window.scrollTo(0, 0);
      return;
    }
    if (window.scrollY === 0) return;
    window.scrollTo(
      0,
      Math.round(cosParameter + cosParameter * Math.cos(scrollCount)),
    );
    oldTimestamp = newTimestamp;
    window.requestAnimationFrame(step);
  }
  window.requestAnimationFrame(step);
};
