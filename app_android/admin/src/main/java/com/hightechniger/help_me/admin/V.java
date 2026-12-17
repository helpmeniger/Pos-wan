package com.hightechniger.help_me.admin;

import android.content.Context;
import android.content.res.ColorStateList;
import android.graphics.Color;
import android.graphics.Typeface;
import android.graphics.drawable.Drawable;
import android.graphics.drawable.GradientDrawable;
import android.graphics.drawable.RippleDrawable;
import android.text.InputType;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.ViewGroup;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.TextView;

/** Petits outils d'interface (couleurs et composants communs). */
final class V {
    static final int BRAND = Color.parseColor("#1F4F96"), BLUE = Color.parseColor("#326FBF"), TEXT = Color.parseColor("#1B2330"),
            MUTED = Color.parseColor("#667386"), BORDER = Color.parseColor("#E2E7EF"), BG = Color.parseColor("#F4F6FA"),
            OK = Color.parseColor("#1E9E62"), BAD = Color.parseColor("#D64545"), WARN = Color.parseColor("#C98A00");

    private V() { }

    static int dp(Context c, float v) { return Math.round(TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, v, c.getResources().getDisplayMetrics())); }

    static GradientDrawable round(Context c, int fill, float r) {
        GradientDrawable g = new GradientDrawable(); g.setColor(fill); g.setCornerRadius(dp(c, r)); return g;
    }

    static GradientDrawable outline(Context c, int fill, int stroke, float r) {
        GradientDrawable g = round(c, fill, r); g.setStroke(dp(c, 1), stroke); return g;
    }

    static Drawable ripple(Drawable d) { return new RippleDrawable(ColorStateList.valueOf(Color.parseColor("#22326FBF")), d, null); }

    static TextView text(Context c, CharSequence s, float sp, int color, boolean bold) {
        TextView t = new TextView(c);
        t.setText(s);
        t.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp);
        t.setTextColor(color);
        if (bold) t.setTypeface(Typeface.create("sans-serif-medium", Typeface.NORMAL));
        return t;
    }

    static TextView button(Context c, String s, int fill, int fg) {
        TextView b = text(c, s, 15.5f, fg, true);
        b.setGravity(Gravity.CENTER);
        b.setPadding(dp(c, 16), dp(c, 14), dp(c, 16), dp(c, 14));
        b.setBackground(ripple(round(c, fill, 26)));
        b.setClickable(true);
        return b;
    }

    static TextView pill(Context c, String s, int color) {
        TextView t = text(c, s, 12, color, true);
        GradientDrawable g = round(c, Color.argb(30, Color.red(color), Color.green(color), Color.blue(color)), 12);
        t.setBackground(g);
        t.setPadding(dp(c, 9), dp(c, 3), dp(c, 9), dp(c, 3));
        return t;
    }

    static EditText field(Context c, LinearLayout parent, String hint, int type) {
        EditText e = new EditText(c);
        e.setHint(hint);
        e.setInputType(type);
        e.setSingleLine((type & InputType.TYPE_TEXT_FLAG_MULTI_LINE) == 0);
        e.setTextSize(15.5f);
        e.setTextColor(TEXT);
        e.setHintTextColor(Color.parseColor("#98A2B3"));
        e.setBackground(outline(c, Color.WHITE, BORDER, 12));
        e.setPadding(dp(c, 14), dp(c, 12), dp(c, 14), dp(c, 12));
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.setMargins(0, dp(c, 6), 0, dp(c, 6));
        parent.addView(e, lp);
        return e;
    }

    static LinearLayout column(Context c) { LinearLayout l = new LinearLayout(c); l.setOrientation(LinearLayout.VERTICAL); return l; }

    static LinearLayout row(Context c) { LinearLayout l = new LinearLayout(c); l.setOrientation(LinearLayout.HORIZONTAL); l.setGravity(Gravity.CENTER_VERTICAL); return l; }

    static LinearLayout.LayoutParams lp(Context c, int w, int h, float l, float t, float r, float b) {
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(w, h);
        p.setMargins(dp(c, l), dp(c, t), dp(c, r), dp(c, b));
        return p;
    }
}
