<!-- The signature at the foot of every page. The home page carries it inside its own footer. -->
<template>
  <p class="credit" lang="en">Design by <a href="https://github.com/jiangmuran" target="_blank" rel="noopener noreferrer">jmr</a></p>
</template>

<style>
.credit { box-sizing: border-box; flex: none; width: 100%; height: var(--credit-h); max-width: calc(var(--appearance-max-width, var(--content-max)) + var(--gutter) * 2); margin: auto auto 0; padding: 0 var(--gutter); color: var(--label-2); font: 500 0.875rem / 1.5 var(--font); }
.credit a { display: inline-block; padding: 6px 0; color: var(--label); font-weight: 650; text-decoration: underline; text-decoration-color: var(--accent); text-decoration-thickness: 3px; text-underline-offset: 4px; transition: text-decoration-color 240ms ease; }
.credit a:hover { text-decoration-color: currentColor; }
.lost + .credit { max-width: none; background: var(--accent); }
.foot .credit { display: block; max-width: none; height: auto; margin: 0; padding: 0; color: inherit; } .foot .credit a { text-decoration: underline; text-decoration-color: currentColor; text-decoration-thickness: 1px; }
@media (max-width: 821px) { .s-page:has(+ .credit) { padding-bottom: 56px; } }
</style>
