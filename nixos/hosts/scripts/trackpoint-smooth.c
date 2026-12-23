#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <fcntl.h>
#include <dirent.h>
#include <math.h>
#include <poll.h>
#include <ctype.h>
#include <linux/input.h>
#include <linux/uinput.h>

typedef struct { int hz; double alpha, base, slope, power, max_gain, deadzone, y_ratio; } Config;

static int find_tp(char *po, size_t psz, char *no, size_t nsz) {
    DIR *d = opendir("/dev/input");
    if (!d) return -1;
    struct dirent *e;
    while ((e = readdir(d))) {
        if (strncmp(e->d_name, "event", 5)) continue;
        char sp[512], nm[256] = {0}, lw[256];
        snprintf(sp, sizeof(sp), "/sys/class/input/%s/device/name", e->d_name);
        FILE *f = fopen(sp, "r");
        if (!f) continue;
        if (fgets(nm, sizeof(nm), f)) {
            nm[strcspn(nm, "\r\n")] = 0;
            for (size_t i = 0; i <= strlen(nm); i++) lw[i] = tolower((unsigned char)nm[i]);
            if (strstr(lw, "trackpoint")) {
                snprintf(po, psz, "/dev/input/%s", e->d_name);
                snprintf(no, nsz, "%s", nm);
                fclose(f); closedir(d); return 0;
            }
        }
        fclose(f);
    }
    closedir(d); return -1;
}

static void emit(int fd, uint16_t t, uint16_t c, int32_t v) {
    struct input_event ie = { .type = t, .code = c, .value = v };
    write(fd, &ie, sizeof(ie));
}

int main(int argc, char **argv) {
    Config c = { 250, 0.68, 3.90, 1.45, 1.80, 9.5, 0.0, 1.00 };
    for (int i = 1; i + 1 < argc; i++) {
        if      (!strcmp(argv[i], "--hz"))       c.hz       = atoi(argv[++i]);
        else if (!strcmp(argv[i], "--alpha"))    c.alpha    = atof(argv[++i]);
        else if (!strcmp(argv[i], "--base"))     c.base     = atof(argv[++i]);
        else if (!strcmp(argv[i], "--slope"))    c.slope    = atof(argv[++i]);
        else if (!strcmp(argv[i], "--power"))    c.power    = atof(argv[++i]);
        else if (!strcmp(argv[i], "--max-gain")) c.max_gain = atof(argv[++i]);
        else if (!strcmp(argv[i], "--deadzone")) c.deadzone = atof(argv[++i]);
        else if (!strcmp(argv[i], "--y-ratio"))  c.y_ratio  = atof(argv[++i]);
    }
    if (c.hz < 30) c.hz = 30; if (c.hz > 1000) c.hz = 1000;
    if (c.alpha <= 0.0) c.alpha = 0.01; if (c.alpha > 1.0) c.alpha = 1.0;

    char sp[512], dn[256];
    if (find_tp(sp, sizeof(sp), dn, sizeof(dn)) < 0) return 1;
    int sfd = open(sp, O_RDONLY | O_NONBLOCK);
    if (sfd < 0 || ioctl(sfd, EVIOCGRAB, 1) < 0) return 1;

    int ufd = open("/dev/uinput", O_WRONLY | O_NONBLOCK);
    if (ufd < 0) return 1;
    ioctl(ufd, UI_SET_EVBIT, EV_KEY); ioctl(ufd, UI_SET_EVBIT, EV_REL);
    ioctl(ufd, UI_SET_KEYBIT, BTN_LEFT); ioctl(ufd, UI_SET_KEYBIT, BTN_RIGHT); ioctl(ufd, UI_SET_KEYBIT, BTN_MIDDLE);
    ioctl(ufd, UI_SET_RELBIT, REL_X); ioctl(ufd, UI_SET_RELBIT, REL_Y);
    ioctl(ufd, UI_SET_RELBIT, REL_WHEEL); ioctl(ufd, UI_SET_RELBIT, REL_HWHEEL);

    struct uinput_setup us = { .id = { BUS_USB, 0x17ef, 0x6009, 1 } };
    strcpy(us.name, "Elan TrackPoint Smooth");
    ioctl(ufd, UI_DEV_SETUP, &us); ioctl(ufd, UI_DEV_CREATE);
    usleep(150000);
    printf("Active: %s (%s) | hz=%d alpha=%.2f base=%.2f slope=%.2f power=%.2f max=%.1f dz=%.2f yr=%.2f\n",
           sp, dn, c.hz, c.alpha, c.base, c.slope, c.power, c.max_gain, c.deadzone, c.y_ratio);
    fflush(stdout);

    struct pollfd pfd = { .fd = sfd, .events = POLLIN };
    double tx = 0, ty = 0, rx = 0, ry = 0;
    int32_t ax = 0, ay = 0;
    int ms = 1000 / c.hz < 1 ? 1 : 1000 / c.hz;

    while (1) {
        if (poll(&pfd, 1, ms) > 0 && (pfd.revents & POLLIN)) {
            struct input_event ie;
            while (read(sfd, &ie, sizeof(ie)) == sizeof(ie)) {
                if (ie.type == EV_REL) {
                    if (ie.code == REL_X) ax += ie.value;
                    else if (ie.code == REL_Y) ay += ie.value;
                    else { emit(ufd, EV_REL, ie.code, ie.value); emit(ufd, EV_SYN, SYN_REPORT, 0); }
                } else if (ie.type == EV_KEY) {
                    emit(ufd, EV_KEY, ie.code, ie.value); emit(ufd, EV_SYN, SYN_REPORT, 0);
                } else if (ie.type == EV_SYN && (ax || ay)) {
                    double dx = ax, dy = ay * c.y_ratio, mag = hypot(dx, dy);
                    if (mag > c.deadzone) {
                        double g = c.base + c.slope * pow(mag / 1.5, c.power);
                        if (g > c.max_gain) g = c.max_gain;
                        tx += dx * g; ty += dy * g;
                    }
                    ax = ay = 0;
                }
            }
        }
        if (fabs(tx) < 0.01 && fabs(ty) < 0.01) { tx = ty = 0; continue; }
        double sx = tx * c.alpha, sy = ty * c.alpha;
        tx -= sx; ty -= sy; rx += sx; ry += sy;
        int32_t ox = (int32_t)trunc(rx), oy = (int32_t)trunc(ry);
        rx -= ox; ry -= oy;
        if (ox || oy) {
            if (ox) emit(ufd, EV_REL, REL_X, ox);
            if (oy) emit(ufd, EV_REL, REL_Y, oy);
            emit(ufd, EV_SYN, SYN_REPORT, 0);
        }
    }
}
