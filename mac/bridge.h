#include <stdint.h>
#include <stdlib.h>
void ftInstall(uintptr_t view);
void ftProbe(void);
void ftHide(void);
void ftPanel(int kind);
void ftPrivacy(void);
void ftCopy(char *text, size_t length);
void ftOpen(char *path, int reveal);
void ftAlert(char *text);
char *ftModel(void);
char *ftFont(char *name);
int ftReduced(void);
