import { createRoot } from 'react-dom/client';
import { ScreenPanel, type Bridge, type FloatingSelection } from './features/chat/ScreenAI';
import { useLanguage } from './i18n';
import '@fontsource-variable/dm-sans';
import './index.css';
import './features/chat/screen-window.css';

const native = (window as any).webkit.messageHandlers.screen;
const sendPanel = (op: string, extra = {}) => native.postMessage({ op, ...extra });
const forward =
  (op: string) =>
  async (...args: unknown[]) => {
    const result = await sendPanel(op, { args });
    if (result.error) throw new Error(result.error);
    return result.value;
  };
const api = {
  CaptureRegion: forward('CaptureRegion'),
  VisualGuideQuestion: forward('VisualGuideQuestion'),
  VisualGuideStep: forward('VisualGuideStep'),
  CancelVisualGuide: forward('CancelVisualGuide'),
  ScreenStorage: forward('ScreenStorage'),
  ScreenSuggestions: forward('ScreenSuggestions'),
  CancelScreenSuggestions: forward('CancelScreenSuggestions'),
  SendPrompt: forward('SendPrompt'),
  GetChatHistory: forward('GetChatHistory'),
  SaveChatHTML: forward('SaveChatHTML'),
};
Object.assign(window, {
  go: { main: { App: api } },
  runtime: {
    ClipboardSetText: (text: string) => sendPanel('copy', { text }),
    BrowserOpenURL: (url: string) => sendPanel('openLink', { args: [url] }),
  },
});
async function run() {
  const selection: FloatingSelection = JSON.parse(await sendPanel('ready'));
  useLanguage.setState({ locale: selection.vi ? 'vi' : 'en' });
  createRoot(document.getElementById('root')!).render(
    <ScreenPanel
      api={api as Bridge}
      floating={selection}
      vi={selection.vi}
      sendPanel={sendPanel}
      preferences={{}}
      refresh={() => sendPanel('refresh')}
    />,
  );
}
void run();
