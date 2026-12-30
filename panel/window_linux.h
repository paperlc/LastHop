#ifndef LASTHOP_WINDOW_LINUX_H
#define LASTHOP_WINDOW_LINUX_H

int lasthop_linux_open(const char *url, const char *title, const char *icon_path, int width, int height);
void lasthop_linux_run(void);
void lasthop_linux_focus(void);

#endif
