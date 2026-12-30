package app

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/auth"
	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/migrate"
	"github.com/pengstem/NetdiskGo/internal/quark"
	"github.com/pengstem/NetdiskGo/internal/remote"
	"github.com/pengstem/NetdiskGo/internal/stream"
	"github.com/pengstem/NetdiskGo/internal/transfer"
)

// Keep active credentials at the top level for older sessions and selftest.
type savedAccount struct {
	baidu.Credentials
	WebDAV *webdavConfig `json:"webdav,omitempty"`
	UK     int64
	Name   string
}

type accountFile struct {
	savedAccount
	Others []savedAccount
}

func (a *App) accountList() []savedAccount {
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	return slices.Clone(a.accounts)
}

// Called with saveMu held.
func (a *App) withoutAccount(uk int64) []savedAccount {
	return slices.DeleteFunc(slices.Clone(a.accounts), func(x savedAccount) bool { return x.UK == uk })
}

func (a *App) writeAccounts() error {
	accounts := a.accounts
	if len(accounts) == 0 {
		return a.store.Clear()
	}
	return a.store.Save(accountFile{accounts[0], accounts[1:]})
}

// phase is where the app is in signing in.
type phase int

const (
	phaseBooting phase = iota // reading the saved session
	phaseLogin                // asking the user to sign in
	phaseReady                // signed in
)

// diskClient is the common file browser and transfer surface.
type diskClient interface {
	baidu.OfflineClient
	transfer.Netdisk
	Receive(context.Context, string, remote.Relay) error
	CreateShare(context.Context, []string, string, int) (string, error)
	Shares(context.Context) ([]baidu.Share, error)
	SharePassword(context.Context, int64) (string, error)
	CancelShares(context.Context, []int64) error
	OpenShare(context.Context, string, string) (*baidu.Shared, error)
	Mkdir(context.Context, string) error
	Rename(context.Context, string, string) error
	Relocate(context.Context, remote.Relocation, []string, []string, string) error
	Delete(context.Context, []string) error
	RecycleList(context.Context) ([]baidu.Recycled, error)
	Restore(context.Context, []int64) error
	Purge(context.Context, []int64) error
	EmptyRecycle(context.Context) error
	User(context.Context) (*baidu.User, error)
	Quota(context.Context) (baidu.Quota, error)
	Credentials() baidu.Credentials
	OnChange(func())
	Search(context.Context, string, string) ([]baidu.File, bool, error)
}

func openDisk(cr baidu.Credentials) diskClient {
	if cr.Provider == quark.Provider {
		return quark.Open(cr)
	}
	return baidu.Open(cr)
}

func openSaved(acc savedAccount) (diskClient, error) {
	if acc.Provider == webdavProvider {
		if acc.WebDAV == nil {
			return nil, errors.New("WebDAV 连接信息不完整，请重新添加")
		}
		return newWebDAVDrive(*acc.WebDAV)
	}
	return openDisk(acc.Credentials), nil
}

func providerName(provider string) string {
	switch provider {
	case quark.Provider:
		return "夸克网盘"
	case webdavProvider:
		return "WebDAV"
	}
	return "百度网盘"
}

func (a *App) isQuark() bool { return a.sess != nil && a.sess.provider == quark.Provider }

func (a *App) isWebDAV() bool { return a.sess != nil && a.sess.provider == webdavProvider }

// readOnly reports whether the signed-in connection refuses changes.
func (a *App) readOnly() bool { return a.isWebDAV() }

// session is the signed-in account.
type session struct {
	client          diskClient
	baidu           *baidu.Client
	provider        string
	user            *baidu.User
	avatar          *ui.Bitmap
	quota           baidu.Quota
	lastMemberCheck time.Time
}

// keyService is the keyring service the session's key is kept under, the
// same for `go run`, `mygo dev` and the packaged app, which each have a
// service of their own in mygo.Secrets.
const keyService = "com.pengstem.baidunetgo"

// Keep the two-argument auth.Keyring contract and MyGo's default access policy.
type sessionKeyring struct{ mygo.SecretsModule }

func (r sessionKeyring) Set(key string, value []byte) error {
	return r.SecretsModule.Set(key, value)
}

// OpenStore finds where the session is kept, nil when it cannot.
func OpenStore() *auth.Store {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Printf("session: %v", err)
		return nil
	}
	primary := sessionKeyring{mygo.Secrets.Service(keyService)}
	if runtime.GOOS == "darwin" {
		// Only consult the previous service for migration. The default
		// service can alias it and prompt again after a denial.
		return &auth.Store{Dir: dir, Older: []auth.Keyring{primary}}
	}
	return &auth.Store{
		Dir:     dir,
		Keyring: primary,
		// Where earlier builds kept the key.
		Older: []auth.Keyring{
			sessionKeyring{mygo.Secrets},
			sessionKeyring{mygo.Secrets.Service(keyService + ".dev")},
			sessionKeyring{mygo.Secrets.Service(mygo.App.Name())},
			sessionKeyring{mygo.Secrets.Service("BaiduNetGo")},
		},
	}
}

// boot signs in with the saved session, else with an account another
// client on this computer is signed in with, else asks to sign in.
func (a *App) boot() {
	if a.bootDemo() {
		return
	}
	if a.store == nil {
		a.phase = phaseLogin
		return
	}
	skip := a.settings.SkipImport
	go func() {
		var cr baidu.Credentials
		var expired error
		var file accountFile
		if err := a.store.Load(&file); err == nil {
			cr = file.Credentials
			a.update(func() { a.login.provider = file.Provider })
			if file.UK != 0 {
				a.saveMu.Lock()
				a.accounts = append([]savedAccount{file.savedAccount}, file.Others...)
				a.saveMu.Unlock()
			}
			c, openErr := openSaved(file.savedAccount)
			if openErr != nil {
				a.signInFailed(openErr, true)
				return
			}
			u, err := c.User(context.Background())
			if err == nil {
				if file.Provider != webdavProvider && file.UK == 0 && u.UK > 0 {
					// Only associate the legacy queue with the verified legacy login.
					old := filepath.Join(a.store.Dir, "transfers.json")
					dst := transferPath(a.store.Dir, u.UK)
					if _, e := os.Stat(dst); os.IsNotExist(e) {
						if e = os.Rename(old, dst); e != nil && !os.IsNotExist(e) {
							log.Printf("transfer migration: %v", e)
						}
					}
				}
				a.signedIn(c, u, false)
				return
			}
			if !errors.Is(err, baidu.ErrNotLoggedIn) {
				// Offline, say: keep the session for the next try.
				a.signInFailed(err, false)
				return
			}
			expired = err
		} else if !errors.Is(err, auth.ErrNoSession) {
			log.Printf("session: %v", err)
		}
		if file.Provider != webdavProvider && file.UK == 0 && !skip && a.migrate(migrate.Find(), cr.BDUSS) {
			return
		}
		if expired != nil {
			a.signInFailed(expired, false)
			return
		}
		a.update(func() { a.phase = phaseLogin })
	}()
}

// migrate signs in with the first of the accounts that still signs in,
// skipping the BDUSS known not to. It reports whether one did.
func (a *App) migrate(accs []migrate.Account, skip string) bool {
	for _, acc := range accs {
		if acc.Creds.BDUSS == skip {
			continue
		}
		c := baidu.Open(acc.Creds)
		u, err := c.User(context.Background())
		if err != nil {
			log.Printf("session: %s: %v", acc.From, err)
			continue
		}
		a.signedIn(c, u, true)
		a.update(func() { a.toast("已迁移"+acc.From+"的登录", "success") })
		return true
	}
	return false
}

func (a *App) signIn(cr baidu.Credentials, fresh bool) {
	a.login.err, a.login.busy = "", true
	go a.signInWith(openDisk(cr), fresh)
}

// signInWith signs in with a client.
func (a *App) signInWith(c diskClient, fresh bool) {
	u, err := c.User(context.Background())
	if err != nil {
		a.signInFailed(err, fresh)
		return
	}
	a.signedIn(c, u, fresh)
}

// signInFailed shows the sign-in screen with why.
func (a *App) signInFailed(err error, fresh bool) {
	a.update(func() {
		a.phase = phaseLogin
		a.login.busy = false
		if fresh || !errors.Is(err, baidu.ErrNotLoggedIn) {
			a.login.err = err.Error()
		} else {
			a.login.err = "登录已过期，请重新登录"
		}
	})
}

// signedIn keeps the session, now and whenever it changes, and shows the
// netdisk. fresh is a sign-in the user (or a migration) just made.
func (a *App) signedIn(c diskClient, u *baidu.User, fresh bool) {
	if !a.fake && u.UK == 0 {
		a.signInFailed(errors.New("无法确认账号 ID，请重新登录"), true)
		return
	}
	if a.store != nil && !a.fake {
		a.saveMu.Lock()
		a.accounts = append([]savedAccount{savedFromClient(c, u)}, a.withoutAccount(u.UK)...)
		a.saving, a.saved, a.savedWebDAV = c, nil, nil
		a.saveMu.Unlock()
		c.OnChange(func() { a.persist(c) })
		a.persist(c)
	}
	a.update(func() {
		if fresh && a.settings.SkipImport {
			a.settings.SkipImport = false
			a.settings.save()
		}
		b, _ := c.(*baidu.Client)
		a.sess = &session{client: c, baidu: b, provider: c.Credentials().Provider, user: u, lastMemberCheck: time.Now()}
		a.login.stopQR()
		a.login = loginState{}
		a.phase = phaseReady
		a.onSignedIn()
	})
	go a.loadProfile(c, u)
}

// updateFor drops late work from an account that has since been switched out.
func (a *App) updateFor(c diskClient, fn func()) {
	a.update(func() {
		if a.sess != nil && a.sess.client == c {
			fn()
		}
	})
}

// savedFromClient is the account record of a client and its user.
func savedFromClient(c diskClient, u *baidu.User) savedAccount {
	acc := savedAccount{UK: u.UK, Name: u.Name}
	if d, ok := c.(*webdavDrive); ok {
		cfg := d.settings()
		acc.Credentials = c.Credentials()
		acc.WebDAV = &cfg
	}
	return acc
}

// persist saves what c, the signed-in client, signs in with, when it
// changed since the last save. It runs on any goroutine.
func (a *App) persist(c diskClient) {
	if a.store == nil || a.fake {
		return
	}
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	if c != a.saving {
		return
	}
	if d, ok := c.(*webdavDrive); ok {
		cfg := d.settings()
		if a.savedWebDAV != nil && *a.savedWebDAV == cfg {
			return
		}
		a.accounts[0].Credentials = c.Credentials()
		a.accounts[0].WebDAV = &cfg
		if err := a.writeAccounts(); err != nil {
			log.Printf("session: save: %v", err)
			return
		}
		a.savedWebDAV = &cfg
		return
	}
	cr := c.Credentials()
	if a.saved != nil && *a.saved == cr {
		return
	}
	a.accounts[0].Credentials = cr
	if err := a.writeAccounts(); err != nil {
		log.Printf("session: save: %v", err)
		return
	}
	a.saved = &cr
}

// loadProfile fetches the avatar and the quota.
func (a *App) loadProfile(c diskClient, u *baidu.User) {
	a.loadQuota(c)
	if u.Avatar == "" {
		return
	}
	data, err := fetchSmall(c, u.Avatar)
	if err != nil {
		return
	}
	if bmp, err := decodeSmallBitmap(data, avatarPixels); err == nil {
		a.updateFor(c, func() { a.sess.avatar = bmp })
	}
}

// signOut forgets the session.
func (a *App) signOut() { a.leaveAccount(true) }

func transferPath(dir string, uk int64) string {
	return filepath.Join(dir, "transfers-"+strconv.FormatInt(uk, 10)+".json")
}

func (a *App) leaveAccount(forget bool) {
	a.stopAgents()
	if forget {
		a.settings.MCP = false
		a.settings.MCPProvider = ""
	}
	provider := a.sess.provider
	defer a.refresh()
	a.settings.SearchHistory, a.settings.SearchUK = nil, 0
	a.query, a.found = "", searchState{}
	if a.store != nil && !a.fake {
		a.saveMu.Lock()
		if forget && len(a.accounts) > 0 {
			a.accounts = a.accounts[1:]
			if err := a.writeAccounts(); err != nil {
				a.toast("移除登录凭据失败："+err.Error(), "error")
			}
		}
		a.saving, a.saved, a.savedWebDAV = nil, nil, nil
		a.saveMu.Unlock()
		// Signed out on purpose: do not sign in with another client's
		// account again by itself.
		a.settings.SkipImport = true
		a.settings.LastDir = nil
		a.settings.save()
	}
	a.finishSMS(baidu.ErrVerificationCanceled)
	a.closePreview()
	a.dlg, a.link, a.shareForm = dialog{}, linkState{}, shareForm{}
	a.slow, a.tileNames = slowClick{}, nil
	a.copyText, a.copyPNG = "", nil
	a.renaming, a.creating, a.flights = nil, nil, nil
	a.cancelTune()
	a.tuning, a.tuneOpen, a.tuneErr, a.tuneStage = false, false, "", ""
	a.onSignedOut()
	if !a.fake {
		a.forgetThumbs() // another account may sign in
	}
	a.sess = nil
	a.login = loginState{provider: provider}
	a.phase = phaseLogin
	a.router = ui.NewRouter("/files")
	a.router.Animation = &motionPanel
	a.lastDir, a.restoringDir = "", ""
}

// onSignedIn starts what the signed-in app shows.
func (a *App) onSignedIn() {
	if b := a.sess.baidu; b != nil {
		b.OnVerification(func(ctx context.Context, v *baidu.Verification) error { return a.requestSMS(b, ctx, v) })
	}
	a.restoreLastDir()
	a.clipCheck = !a.readOnly()
	a.startThumbs()
	a.startTransfers()
	a.startAgents()
	if open := a.sys.pendingNotification; open != nil {
		a.sys.pendingNotification = nil
		open()
	}
	if srv, err := stream.Start(a.sess.client, baidu.Expired); err == nil {
		a.stream = srv
	} else {
		log.Printf("stream: %v", err)
	}
	a.useSettings()
	a.maybeTune()
}

// onSignedOut stops the work of the session.
func (a *App) onSignedOut() {
	a.login.stopQR()
	a.stopRelay()
	a.stopThumbs()
	if a.stream != nil {
		a.stream.Close()
		a.stream = nil
	}
	a.stopTransfers()
	a.shares, a.offline, a.recycle = sharesState{}, offlineState{}, recycleState{}
	a.listings = nil
}
