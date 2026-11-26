#ifndef WALKER_LIBARCHIVE_H
#define WALKER_LIBARCHIVE_H

#include <archive.h>
#include <archive_entry.h>
#include <stdint.h>
#include <stdlib.h>

typedef struct {
	uintptr_t handle;
	void *buffer;
	size_t size;
} walker_source;

int walker_open(struct archive *archive, walker_source *source);
void walker_set_error(struct archive *archive, const char *message);
int walker_entry_regular(struct archive_entry *entry);

#endif
