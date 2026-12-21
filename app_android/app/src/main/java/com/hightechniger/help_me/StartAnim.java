package com.hightechniger.help_me;

import android.animation.Animator;
import android.animation.AnimatorSet;
import android.animation.ObjectAnimator;
import android.animation.ValueAnimator;
import android.view.View;
import android.view.animation.DecelerateInterpolator;
import android.view.animation.PathInterpolator;

/** Animations sobres des écrans de démarrage (apparition, onde du logo, flottement). */
public final class StartAnim {
    private StartAnim() {}

    private static final PathInterpolator EASE = new PathInterpolator(0.2f, 0f, 0f, 1f);

    /** Apparition en cascade : chaque vue monte légèrement en devenant visible. */
    public static void entrance(View... views) {
        long delay = 0;
        for (View v : views) {
            if (v == null) continue;
            riseIn(v, delay);
            delay += 90;
        }
    }

    public static void riseIn(View v, long delay) {
        float dy = 18 * v.getResources().getDisplayMetrics().density;
        v.setAlpha(0f);
        v.setTranslationY(dy);
        v.animate().alpha(1f).translationY(0f).setStartDelay(delay).setDuration(520).setInterpolator(EASE).start();
    }

    /** Apparition avec léger zoom (photo, logo). */
    public static void zoomIn(View v, long delay) {
        v.setAlpha(0f);
        v.setScaleX(0.92f);
        v.setScaleY(0.92f);
        v.animate().alpha(1f).scaleX(1f).scaleY(1f).setStartDelay(delay).setDuration(700).setInterpolator(EASE).start();
    }

    /** Onde : le cercle grandit et s'efface, en boucle. */
    public static Animator pulse(View ring, long delay) {
        ObjectAnimator sx = ObjectAnimator.ofFloat(ring, View.SCALE_X, 1f, 1.45f);
        ObjectAnimator sy = ObjectAnimator.ofFloat(ring, View.SCALE_Y, 1f, 1.45f);
        ObjectAnimator a = ObjectAnimator.ofFloat(ring, View.ALPHA, 0.9f, 0f);
        for (ValueAnimator x : new ValueAnimator[]{sx, sy, a}) {
            x.setRepeatCount(ValueAnimator.INFINITE);
            x.setDuration(1800);
        }
        AnimatorSet set = new AnimatorSet();
        set.playTogether(sx, sy, a);
        set.setInterpolator(new DecelerateInterpolator());
        set.setStartDelay(delay);
        set.start();
        return set;
    }

    /** Flottement très lent de haut en bas (photo d'accueil). */
    public static Animator floating(View v) {
        float d = 6 * v.getResources().getDisplayMetrics().density;
        ObjectAnimator f = ObjectAnimator.ofFloat(v, View.TRANSLATION_Y, -d, d);
        f.setDuration(3200);
        f.setRepeatMode(ValueAnimator.REVERSE);
        f.setRepeatCount(ValueAnimator.INFINITE);
        f.setInterpolator(new android.view.animation.AccelerateDecelerateInterpolator());
        f.setStartDelay(900);
        f.start();
        return f;
    }

}
