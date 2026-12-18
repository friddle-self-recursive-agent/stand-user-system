import '../styles/user-workbench.css';
import { render } from './screens/user-workbench.js';
export const title = '用户工作台';
const directory = ['user/directory', 'user/groups', 'user/roles'];
export const navigation = [
  ['目录', ...directory.flatMap(path => [path, path + '/actions/new', path + '/:name']), 'user'],
  ['身份来源', 'user/sources'], ['我的权限', 'user/access'],
  ['个人凭据', 'user/credentials', 'user/credentials/:name'], ['飞书通讯录', 'user/feishu'],
];
export const pages = navigation.flatMap(([, ...routes]) => routes.map(route => [route, render]));
