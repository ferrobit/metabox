#ifndef METABOX_GUI_H
#define METABOX_GUI_H

typedef struct {
    int x;
    int y;
    int width;
    int height;
    int maximized;
} metabox_geometry;

const char *metabox_gui_open(void);
int metabox_gui_run(const char *title, const char *url, const void *icon, unsigned long icon_size,
                    metabox_geometry *geometry);

#endif
