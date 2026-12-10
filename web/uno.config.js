import { defineConfig } from '@unocss/vite'
import presetWind3 from '@unocss/preset-wind3'
import transformerDirectives from '@unocss/transformer-directives'

export default defineConfig({
  theme: {
    backgroundColor: {
      main: 'var(--si-sys-color-background-0)',
      surface: 'var(--si-sys-color-background-1)',
      elevated: 'var(--si-sys-color-background-2)'
    },
    textColor: {
      active: 'var(--si-sys-color-text-accent)',
      primary: 'var(--si-sys-color-text-primary)',
      secondary: 'var(--si-sys-color-text-secondary)'
    },
    shadowColor: {
      active: 'var(--si-sys-color-border-accent)'
    },
    borderColor: {
      'table-border': 'var(--si-sys-color-border-4)',
      subtle: 'var(--si-sys-color-border-3)'
    }
  },
  presets: [
    presetWind3({ dark: 'class' })
  ],
  transformers: [
    transformerDirectives()
  ]
})
