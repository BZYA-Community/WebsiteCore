import type Icon from './components/Icon.vue';
import type Brand from './components/Brand.vue';
import type PersonLink from './components/PersonLink.vue';
import type Art from './components/Art.vue';
declare module 'vue' {
  export interface GlobalComponents {
    PersonLink: typeof PersonLink;
    Icon: typeof Icon;
    Brand: typeof Brand;
    Art: typeof Art;
  }
}
export {};
