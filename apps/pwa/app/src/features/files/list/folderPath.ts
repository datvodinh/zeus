export const folderPath = (project: string, dir: string) =>
  dir ? `/p/${project}/files/all/${encodeURIComponent(dir)}` : `/p/${project}/files`;
