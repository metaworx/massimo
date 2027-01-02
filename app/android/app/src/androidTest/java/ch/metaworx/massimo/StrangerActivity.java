// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ch.metaworx.massimo;

import android.app.Activity;
import android.content.ComponentName;
import android.content.Intent;
import android.content.ServiceConnection;
import android.os.Bundle;
import android.os.IBinder;
import android.os.Parcel;
import android.os.RemoteException;
import android.util.Log;

/**
 * StrangerActivity is an app that is not the add-on's own (LocalAddonTest.anotherAppIsRefused): it binds the add-on's
 * LinkService by its class name, as any app can, and makes every call of the link, each as a raw binder transaction by
 * its place in IMassimoServer.aidl, and writes under the tag MassimoStranger what each was answered with. It runs in the
 * test APK's own process, under the test APK's uid, which is signed with the app's key: the add-on must refuse it by its
 * package all the same. Written in Java with the framework alone, since the test APK holds no class of the app's or of its
 * libraries, the :link module and Kotlin's runtime among them.
 */
public final class StrangerActivity extends Activity {
    /** TAG is the log's tag of what it was answered. */
    static final String TAG = "MassimoStranger";

    private static final String SERVICE = "ch.metaworx.massimo.server.LinkService";
    private static final String DESCRIPTOR = "ch.metaworx.massimo.link.IMassimoServer";

    // the methods of IMassimoServer in the order of the AIDL, which is their transaction codes from FIRST_CALL_TRANSACTION
    private static final String[] CALLS = {
        "protocol", "status", "setMode", "setLan", "setBoot", "attach", "detach", "foreground", "createOwner", "setPassword", "users",
        "setMaintenance", "deleteData",
    };

    private String run = "";
    private boolean bound;

    private final ServiceConnection connection = new ServiceConnection() {
        @Override
        public void onServiceConnected(ComponentName name, IBinder service) {
            say("bound");
            for (int i = 0; i < CALLS.length; i++) {
                say(CALLS[i] + " " + call(service, i));
            }
            say("done");
            finish();
        }

        @Override
        public void onServiceDisconnected(ComponentName name) {
        }
    };

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        run = getIntent().getStringExtra("run");
        String addon = getIntent().getStringExtra("addon");
        Intent intent = new Intent().setClassName(addon, SERVICE);
        bound = bindService(intent, connection, BIND_AUTO_CREATE);
        if (!bound) {
            say("unbound");
            finish();
        }
    }

    @Override
    protected void onDestroy() {
        if (bound) {
            unbindService(connection);
        }
        super.onDestroy();
    }

    private void say(String what) {
        Log.i(TAG, run + " " + what);
    }

    // call makes the method i of the link and returns "answered", or the simple name of what it threw.
    private static String call(IBinder service, int i) {
        Parcel data = Parcel.obtain();
        Parcel reply = Parcel.obtain();
        try {
            data.writeInterfaceToken(DESCRIPTOR);
            switch (CALLS[i]) {
                case "setMode":
                    data.writeString("permanent");
                    break;
                case "setLan":
                case "setBoot":
                    data.writeInt(1);
                    break;
                case "attach":
                case "detach":
                    data.writeStrongBinder(null);
                    break;
                case "foreground":
                    data.writeStrongBinder(null);
                    data.writeInt(1);
                    break;
                case "createOwner":
                    data.writeString("eve");
                    data.writeString("stranger-made-7314");
                    break;
                case "setPassword":
                    data.writeString("eve");
                    data.writeString("stranger-set-9052");
                    data.writeInt(1);
                    break;
                case "setMaintenance":
                    data.writeInt(1);
                    break;
                default:
                    break;
            }
            service.transact(IBinder.FIRST_CALL_TRANSACTION + i, data, reply, 0);
            reply.readException();
            return "answered";
        } catch (RemoteException | RuntimeException e) {
            return e.getClass().getSimpleName();
        } finally {
            reply.recycle();
            data.recycle();
        }
    }
}
