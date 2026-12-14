import type { ThemeConfig } from 'antd'

export const theme: ThemeConfig = {
  token: {
    colorPrimary: '#0f5c6e',
    colorInfo: '#0f5c6e',
    colorTextBase: '#17222e',
    // antd derives muddy tints and faint text from these dark colours, so set them.
    colorTextDescription: '#52606d',
    colorPrimaryBg: '#e2eff2',
    colorInfoBg: '#eef6f8',
    colorInfoBorder: '#b7d5dc',
    colorBgLayout: '#f4f6f8',
    borderRadius: 4,
    fontFamily: "'Public Sans Variable', system-ui, sans-serif",
    fontSize: 15,
  },
  components: {
    Layout: { siderBg: '#ffffff', headerBg: '#ffffff' },
  },
}
