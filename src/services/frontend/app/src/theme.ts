import type { ThemeConfig } from 'antd'

export const theme: ThemeConfig = {
  token: {
    colorPrimary: '#5b3a78',
    colorInfo: '#5b3a78',
    colorTextBase: '#241b2f',
    // antd derives muddy tints and faint text from these dark colours, so set them.
    colorTextDescription: '#61566e',
    colorPrimaryBg: '#efe8f5',
    colorPrimaryBgHover: '#e2d6ec',
    colorInfoBg: '#f6f2fa',
    colorInfoBorder: '#d3c3e1',
    borderRadius: 6,
    fontFamily: "'Lexend Variable', system-ui, sans-serif",
    fontSize: 15,
  },
}
