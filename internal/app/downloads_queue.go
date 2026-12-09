package app

import (
	"fmt"
	"strconv"
)

// What the download queue holds and how it is changed, now that it has no
// window of its own: the songs waiting, the one downloading, the ones that
// failed.

// dropChosen takes the chosen songs out of q, stops the running one if it
// was chosen, and says how many went.
func dropChosen[T any, K jobKey[T]](q *jobQueue[T, K], selected map[string]bool, stop func()) int {
	n, running := q.drop(selected)
	if running {
		n++
		stop()
	}
	return n
}

// downloadQueueCount is the songs waiting and failed.
func (a *app) downloadQueueCount() int { return a.dl.queue.count() }

// cancelSelectedDownloads takes the chosen songs out of the queue, cancels
// the one downloading if it was chosen, and forgets the chosen ones that
// failed.
func (a *app) cancelSelectedDownloads() {
	if len(a.dl.selected) == 0 {
		return
	}
	if n := dropChosen(&a.dl.queue, a.dl.selected, a.cancelDownload); n > 0 {
		a.toast = fmt.Sprintf("已取消 %d 项下载", n)
	}
	a.dl.selected = map[string]bool{}
	a.saveDownloadQueue()
	a.redraw()
}

func (a *app) clearDownloadQueue() {
	a.dl.selected = map[string]bool{}
	if a.dl.queue.clear() {
		a.cancelDownload()
	}
	a.toast = "已清空下载队列"
	a.saveDownloadQueue()
	a.redraw()
}

// removeDownload takes one song out of the queue, cancels it while it is
// the one downloading, or forgets it once it failed.
func (a *app) removeDownload(id int64) {
	key := strconv.FormatInt(id, 10)
	delete(a.dl.selected, key)
	tr, how := a.dl.queue.remove(key)
	switch how {
	case wasRunning:
		a.cancelDownload()
		return
	case wasWaiting:
		a.toast = "已从下载队列移除：" + tr.Name
	}
	a.saveDownloadQueue()
	a.redraw()
}

func songID(key string) int64 {
	id, _ := strconv.ParseInt(key, 10, 64)
	return id
}
