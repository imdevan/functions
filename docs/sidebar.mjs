import config from './config.mjs';

const apiReference = {
  label: 'API Reference',
  items: [
    { label: 'alias', link: '/api/alias' },
    { label: 'app', link: '/api/app' },
    { label: 'config', link: '/api/config' },
    { label: 'domain', link: '/api/domain' },
    { label: 'errors', link: '/api/errors' },
    { label: 'flags', link: '/api/flags' },
    { label: 'ui', link: '/api/ui' },
    { label: 'utils', link: '/api/utils' },
    { label: 'workflow', link: '/api/workflow' },
    {
      label: 'Adapters',
      items: [],
    },
  ],
};

const sidebar = [
  { label: 'funcs', link: '/' },
  { label: 'Install', link: '/install' },
  { label: 'Commands', items: [
    { label: 'funcs', link: '/commands/funcs' },
    { label: 'add', link: '/commands/add' },
    { label: 'completion', link: '/commands/completion' },
    {
      label: 'config',
      items: [
        { label: 'config', link: '/commands/config' },
        { label: 'config init', link: '/commands/config-init' },
      ],
    },
    { label: 'edit', link: '/commands/edit' },
    { label: 'eject-templates', link: '/commands/eject-templates' },
    { label: 'import', link: '/commands/import' },
    { label: 'list', link: '/commands/list' },
    { label: 'open', link: '/commands/open' },
    { label: 'remove', link: '/commands/remove' },
    { label: 'run', link: '/commands/run' },
    { label: 'search', link: '/commands/search' },
    { label: 'sync', link: '/commands/sync' },

  ] },
  { label: 'Configuration', link: '/configuration' },
];

const isProduction = process.env.NODE_ENV === 'production';
if (!isProduction) {
  sidebar.push(apiReference);
}

export default sidebar;
