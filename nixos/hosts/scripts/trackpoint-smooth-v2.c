#define _POSIX_C_SOURCE 199309L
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
#include <time.h>
#include <linux/input.h>
#include <linux/uinput.h>

#ifndef M_PI
#define M_PI 3.14159265358979323846
#endif

typedef struct { int hz, sens, speed; double min_cutoff, beta, curve, deadzone, y_ratio; } Config;

static double now_sec(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return ts.tv_sec + ts.tv_nsec * 1e-9;
}

static double oe_alpha(double dt, double cutoff) {
    double tau = 1.0 / (2.0 * M_PI * cutoff);
    return 1.0 / (1.0 + tau / dt);
}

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
    if (write(fd, &ie, sizeof(ie)) < 0) {}
}

int main(int argc, char **argv) {
    Config c = { 250, 165, 125, 1.20, 0.008, 1.35, 0.0, 1.12 };
    for (int i = 1; i + 1 < argc; i++) {
        if      (!strcmp(argv[i], "--hz"))         c.hz         = atoi(argv[++i]);
        else if (!strcmp(argv[i], "--sens"))       c.sens       = atoi(argv[++i]);
        else if (!strcmp(argv[i], "--speed"))      c.speed      = atoi(argv[++i]);
        else if (!strcmp(argv[i], "--min-cutoff")) c.min_cutoff = atof(argv[++i]);
        else if (!strcmp(argv[i], "--beta"))       c.beta       = atof(argv[++i]);
        else if (!strcmp(argv[i], "--curve"))      c.curve      = atof(argv[++i]);
        else if (!strcmp(argv[i], "--deadzone"))   c.deadzone   = atof(argv[++i]);
        else if (!strcmp(argv[i], "--y-ratio"))    c.y_ratio    = atof(argv[++i]);
    }
    if (c.hz < 30) c.hz = 30; if (c.hz > 1000) c.hz = 1000;
    if (c.min_cutoff < 0.05) c.min_cutoff = 0.05;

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
    nanosleep(&(struct timespec){0, 150000000}, NULL);
    printf("Active v2 (1-Euro X250): %s (%s) | hz=%d sens=%d speed=%d cutoff=%.2f beta=%.4f curve=%.2f\n",
           sp, dn, c.hz, c.sens, c.speed, c.min_cutoff, c.beta, c.curve);
    fflush(stdout);

    struct pollfd pfd = { .fd = sfd, .events = POLLIN };
    double tvx = 0, tvy = 0, cvx = 0, cvy = 0, dvx = 0, dvy = 0, rx = 0, ry = 0;
    double last_pkt = 0, last_tick = now_sec();
    int32_t ax = 0, ay = 0;
    int ms = 1000 / c.hz < 1 ? 1 : 1000 / c.hz;
    double sens_scale = c.sens / 128.0;
    double speed_scale = (c.speed / 100.0) * 1.45;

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
                    double t = now_sec();
                    double dt = (last_pkt > 0) ? (t - last_pkt) : 0.012;
                    if (dt < 0.006) dt = 0.006;
                    if (dt > 0.035) dt = 0.012;
                    last_pkt = t;

                    double dx = ax * sens_scale, dy = ay * sens_scale * c.y_ratio;
                    double mag = hypot(dx, dy);
                    if (mag > c.deadzone) {
                        double rate = mag / dt;
                        double norm = rate / 220.0;
                        double mult = (0.55 + 0.65 * pow(norm, c.curve)) * speed_scale;
                        if (mult > 5.5) mult = 5.5;
                        tvx = (dx / dt) * mult;
                        tvy = (dy / dt) * mult;
                    }
                    ax = ay = 0;
                }
            }
        }
        double now = now_sec();
        double tick_dt = now - last_tick;
        if (tick_dt <= 0.0 || tick_dt > 0.02) tick_dt = 1.0 / c.hz;
        last_tick = now;

        if (now - last_pkt > 0.022) { tvx = 0; tvy = 0; }

        // One-Euro adaptive filter
        double raw_dvx = (tvx - cvx) / tick_dt;
        double raw_dvy = (tvy - cvy) / tick_dt;
        double a_d = oe_alpha(tick_dt, 1.0);
        dvx += (raw_dvx - dvx) * a_d;
        dvy += (raw_dvy - dvy) * a_d;

        double ed_speed = hypot(dvx, dvy);
        double cutoff = c.min_cutoff + c.beta * ed_speed;
        double a = oe_alpha(tick_dt, cutoff);

        cvx += (tvx - cvx) * a;
        cvy += (tvy - cvy) * a;

        if (fabs(cvx) < 1.0 && fabs(cvy) < 1.0 && tvx == 0 && tvy == 0) {
            cvx = cvy = dvx = dvy = 0;
            continue;
        }
        rx += cvx * tick_dt;
        ry += cvy * tick_dt;
        int32_t ox = (int32_t)trunc(rx), oy = (int32_t)trunc(ry);
        rx -= ox; ry -= oy;
        if (ox || oy) {
            if (ox) emit(ufd, EV_REL, REL_X, ox);
            if (oy) emit(ufd, EV_REL, REL_Y, oy);
            emit(ufd, EV_SYN, SYN_REPORT, 0);
        }
    }
}
