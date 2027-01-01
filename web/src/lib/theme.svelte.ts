// 主题状态：自动 / 亮 / 暗。
// 落点是 <html> 的 .dark class（index.css 的 dark 变体挂在它上面），
// 由 ThemeStore 统一写入；auto 跟随系统并订阅变化。

export type Theme = 'light' | 'dark' | 'auto';

const THEME_KEY = 'youlv.theme';

function systemPrefersDark(): boolean {
  return window.matchMedia?.('(prefers-color-scheme: dark)').matches ?? false;
}

function stored(): Theme {
  try {
    const v = localStorage.getItem(THEME_KEY);
    return v === 'light' || v === 'dark' || v === 'auto' ? v : 'auto';
  } catch {
    // 隐私模式下读不了，退回跟随系统
    return 'auto';
  }
}

class ThemeStore {
  /** 用户选择（含 auto），设置页的三段式按钮读它 */
  choice = $state<Theme>(stored());

  #started = false;

  /** 把当前选择落到 <html> 上，并订阅系统偏好变化。由根布局 onMount 调一次。 */
  start(): void {
    if (this.#started) return;
    this.#started = true;
    this.#apply();
    const mq = window.matchMedia('(prefers-color-scheme: dark)');
    mq.addEventListener('change', () => {
      if (this.choice === 'auto') this.#apply();
    });
  }

  set(next: Theme): void {
    this.choice = next;
    try {
      localStorage.setItem(THEME_KEY, next);
    } catch {
      // 隐私模式下写不了，本次会话内存里的值仍然生效
    }
    this.#apply();
  }

  #apply(): void {
    const dark = this.choice === 'dark' || (this.choice === 'auto' && systemPrefersDark());
    document.documentElement.classList.toggle('dark', dark);
  }
}

export const theme = new ThemeStore();
