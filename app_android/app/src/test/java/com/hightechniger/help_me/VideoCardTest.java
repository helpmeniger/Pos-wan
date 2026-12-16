package com.hightechniger.help_me;

import android.app.Activity;
import android.content.Intent;
import org.junit.Test;
import org.junit.runner.RunWith;
import org.robolectric.Robolectric;
import org.robolectric.RobolectricTestRunner;
import org.robolectric.annotation.Config;
import org.robolectric.annotation.GraphicsMode;

@RunWith(RobolectricTestRunner.class)
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@Config(sdk = 35, qualifiers = "w411dp-h891dp-xxhdpi")
public class VideoCardTest {
    @Test public void card() throws Exception {
        Activity a = Robolectric.buildActivity(LessonReaderActivity.class, new Intent().putExtra("lesson", "ordinateur-05")).setup().get();
        ScreensTest.shot(a, "v_lecon_video", 0);
        for (String code : new String[]{"2019", "2018", "2001", "2002", "2025", "2016", "1000", "1001", "1011", "1006", "1010", "1013", "2003", "2014", "1003", "1007", "1018", "P001", "P002", "P003", "1004", "1008", "1016", "2004", "2005", "2015", "1009", "1012", "1014", "1015", "1017", "P004", "W007", "W008"})
            org.junit.Assert.assertTrue(code, AnimLessonActivity.exists(a, code));
        com.hightechniger.help_me.ui.Course course = com.hightechniger.help_me.ui.Course.get(a);
        org.junit.Assert.assertEquals("P004", AnimLessonActivity.codeFor(a, course.lesson("powerpoint-x001")));
        org.junit.Assert.assertEquals("P002", AnimLessonActivity.codeFor(a, course.lesson("powerpoint-x002")));
        org.junit.Assert.assertEquals("P001", AnimLessonActivity.codeFor(a, course.lesson("powerpoint-x003")));
        org.junit.Assert.assertEquals("W007", AnimLessonActivity.codeFor(a, course.lesson("word-07")));
        org.junit.Assert.assertEquals("W008", AnimLessonActivity.codeFor(a, course.lesson("word-08")));
        org.junit.Assert.assertEquals("1004", AnimLessonActivity.codeFor(a, course.lesson("word-04")));
        org.junit.Assert.assertEquals("1015", AnimLessonActivity.codeFor(a, course.lesson("excel-03")));
        org.junit.Assert.assertEquals("1017", AnimLessonActivity.codeFor(a, course.lesson("excel-09")));
        org.junit.Assert.assertEquals("P003", AnimLessonActivity.codeFor(a, course.lesson("powerpoint-x006")));
        Robolectric.buildActivity(AnimLessonActivity.class, new Intent().putExtra(AnimLessonActivity.EXTRA_CODE, "2019")).setup().pause().destroy();
        Robolectric.buildActivity(SimulatorActivity.class, new Intent()).setup().pause().destroy();
    }
}
