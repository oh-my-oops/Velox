// confirmed asks before something that deletes. In the desktop app the
// dialog plugin's confirm() answers with a promise, so it must be awaited.
export const confirmed = (message: string): Promise<boolean> =>
  Promise.resolve(window.confirm(message) as boolean | Promise<boolean>)
