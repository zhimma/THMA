export default defineAppConfig({
  pages: [
    'pages/home/index',
    'pages/login/index',
    'pages/assistant/index',
    'pages/archive/index',
    'pages/records/list/index',
    'pages/records/detail/index',
    'pages/timeline/index',
    'pages/trends/index',
    'pages/family/index'
  ],
  window: {
    backgroundTextStyle: 'light',
    navigationBarBackgroundColor: '#F5F8FF',
    navigationBarTitleText: 'AI健康助手',
    navigationBarTextStyle: 'black',
    backgroundColor: '#F5F8FF'
  },
  tabBar: {
    color: '#6B7894',
    selectedColor: '#165DFF',
    backgroundColor: '#FFFFFF',
    borderStyle: 'white',
    list: [
      {
        pagePath: 'pages/home/index',
        text: '首页'
      },
      {
        pagePath: 'pages/records/list/index',
        text: '健康档案'
      },
      {
        pagePath: 'pages/assistant/index',
        text: 'AI助手'
      },
      {
        pagePath: 'pages/trends/index',
        text: '提醒'
      },
      {
        pagePath: 'pages/family/index',
        text: '我的'
      }
    ]
  }
});
