package com.hightechniger.help_me;

import android.view.View;
import android.widget.TextView;

import androidx.appcompat.app.AppCompatActivity;

import org.junit.Test;
import org.junit.runner.RunWith;
import org.robolectric.Robolectric;
import org.robolectric.RobolectricTestRunner;
import org.robolectric.annotation.Config;
import org.robolectric.annotation.GraphicsMode;

/** Captures des écrans de démarrage (ouverture, connexion, accueil), sans Firebase. */
@RunWith(RobolectricTestRunner.class)
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@Config(sdk = 35, qualifiers = "w411dp-h891dp-xxhdpi")
public class StartScreensTest {

    public static class Host extends AppCompatActivity {
        @Override protected void onCreate(android.os.Bundle b) {
            setTheme(R.style.Theme_HelpMe_Start);
            super.onCreate(b);
        }
    }

    private Host host(int layout) {
        Host a = Robolectric.buildActivity(Host.class).setup().get();
        a.setContentView(layout);
        return a;
    }

    @Test public void opening() throws Exception {
        Host a = host(R.layout.activity_login);
        a.findViewById(R.id.formGroup).setVisibility(View.GONE);
        a.findViewById(R.id.tvSupport).setVisibility(View.GONE);
        a.findViewById(R.id.progressBar).setVisibility(View.VISIBLE);
        a.findViewById(R.id.textStatus).setVisibility(View.VISIBLE);
        a.findViewById(R.id.pulseRing).setAlpha(0.5f);
        a.findViewById(R.id.pulseRing).setScaleX(1.25f);
        a.findViewById(R.id.pulseRing).setScaleY(1.25f);
        ScreensTest.shot(a, "start_1_ouverture", 0);
    }

    @Test public void login() throws Exception {
        Host a = host(R.layout.activity_login);
        ScreensTest.shot(a, "start_2_connexion", 0);
    }

    @Test public void welcome() throws Exception {
        Host a = host(R.layout.activity_main2);
        ((TextView) a.findViewById(R.id.avatar)).setText("A");
        ScreensTest.shot(a, "start_3_accueil", 0);
        a.findViewById(R.id.containerUserInfo).setVisibility(View.VISIBLE);
        ((TextView) a.findViewById(R.id.userdetails)).setText("aicha.issa@helpme.ne");
        ((TextView) a.findViewById(R.id.textnombre)).setText("Ouvertures de l’application : 12");
        ScreensTest.shot(a, "start_4_accueil_compte", 0);
    }
}
