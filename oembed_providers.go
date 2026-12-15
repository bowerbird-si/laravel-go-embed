// Ported from embed/embed 4.8.1 (MIT) and iamcal/oembed (MIT).
// SPDX-FileCopyrightText: 2017 Oscar Otero Marzoa
// SPDX-FileCopyrightText: 2016 Cal Henderson

package embed

import "strings"

type oembedProvider struct {
	endpoint string
	patterns []string
}

// oembedProviders mirrors embed/embed v4.8.1 src/resources/oembed.php in
// exact declaration order. Each pattern matches the URL after stripping the
// http:// or https:// scheme prefix, using case-insensitive '*' wildcards.
var oembedProviders = []oembedProvider{
	{
		endpoint: "http://www.23hq.com/23/oembed",
		patterns: []string{
			"www.23hq.com/*/photo/*",
		},
	},
	{
		endpoint: "https://playout.3qsdn.com/oembed",
		patterns: []string{
			"playout.3qsdn.com/embed/*",
		},
	},
	{
		endpoint: "https://api.abraia.me/oembed",
		patterns: []string{
			"store.abraia.me/*",
		},
	},
	{
		endpoint: "https://oembed.acast.com/v1/embed-player",
		patterns: []string{
			"play.acast.com/s/*",
		},
	},
	{
		endpoint: "https://secure.actblue.com/cf/oembed",
		patterns: []string{
			"secure.actblue.com/donate/*",
		},
	},
	{
		endpoint: "https://adilo.bigcommand.com/web/oembed",
		patterns: []string{
			"adilo.bigcommand.com/watch/*",
		},
	},
	{
		endpoint: "https://openapi.afreecatv.com/oembed/embedinfo",
		patterns: []string{
			"vod.afreecatv.com/player/",
			"v.afree.ca/ST/",
			"vod.afreecatv.com/ST/",
			"vod.afreecatv.com/PLAYER/STATION/",
			"play.afreecatv.com/",
		},
	},
	{
		endpoint: "https://viewer.altium.com/shell/oembed",
		patterns: []string{
			"altium.com/viewer/*",
		},
	},
	{
		endpoint: "https://api.altrulabs.com/api/v1/social/oembed",
		patterns: []string{
			"app.altrulabs.com/*/*?answer_id=*",
			"app.altrulabs.com/player/*",
		},
	},
	{
		endpoint: "https://live.amcharts.com/oembed",
		patterns: []string{
			"live.amcharts.com/*",
		},
	},
	{
		endpoint: "https://api.amtraker.com/v3/oembed",
		patterns: []string{
			"amtraker.com/trains/*",
			"amtraker.com/trains/*/*",
			"*.amtraker.com/trains/*",
			"*.amtraker.com/trains/*/*",
		},
	},
	{
		endpoint: "https://animatron.com/oembed/json",
		patterns: []string{
			"www.animatron.com/project/*",
			"animatron.com/project/*",
		},
	},
	{
		endpoint: "http://animoto.com/oembeds/create",
		patterns: []string{
			"animoto.com/play/*",
		},
	},
	{
		endpoint: "https://api.anniemusic.app/api/v1/oembed",
		patterns: []string{
			"anniemusic.app/t/*",
			"anniemusic.app/p/*",
		},
	},
	{
		endpoint: "https://us-central1-themerax-cc903.cloudfunctions.net/playgroundApi/oembed",
		patterns: []string{
			"appforcestudio.com/playground/*",
		},
	},
	{
		endpoint: "https://podcasts.apple.com/api/oembed",
		patterns: []string{
			"podcasts.apple.com/*",
		},
	},
	{
		endpoint: "https://storymaps.arcgis.com/oembed",
		patterns: []string{
			"storymaps.arcgis.com/stories/*",
		},
	},
	{
		endpoint: "https://app.archivos.digital/oembed/",
		patterns: []string{
			"app.archivos.digital/app/view/*",
		},
	},
	{
		endpoint: "https://studio.assemblrworld.com/api/oembed",
		patterns: []string{
			"*.studio.assemblrworld.com/creation/*",
			"studio.assemblrworld.com/creation/*",
			"*.app-edu.assemblrworld.com/Creation/*",
			"app-edu.assemblrworld.com/Creation/*",
			"assemblr.world/*",
			"editor.assemblrworld.com/*",
			"*.assemblrworld.com/creation/*",
			"*.assemblrworld.com/Creation/*",
		},
	},
	{
		endpoint: "https://api.audio.com/oembed",
		patterns: []string{
			"audio.com/*",
			"www.audio.com/*",
		},
	},
	{
		endpoint: "https://audioboom.com/publishing/oembed.json",
		patterns: []string{
			"audioboom.com/channels/*",
			"audioboom.com/channel/*",
			"audioboom.com/playlists/*",
			"audioboom.com/podcasts/*",
			"audioboom.com/podcast/*",
			"audioboom.com/posts/*",
			"audioboom.com/episodes/*",
		},
	},
	{
		endpoint: "https://audioclip.naver.com/oembed",
		patterns: []string{
			"audioclip.naver.com/channels/*/clips/*",
			"audioclip.naver.com/audiobooks/*",
		},
	},
	{
		endpoint: "https://audiomack.com/oembed",
		patterns: []string{
			"audiomack.com/*/song/*",
			"audiomack.com/*/album/*",
			"audiomack.com/*/playlist/*",
		},
	},
	{
		endpoint: "https://podcasts.audiomeans.fr/services/oembed",
		patterns: []string{
			"podcasts.audiomeans.fr/*",
		},
	},
	{
		endpoint: "https://audius.co/oembed",
		patterns: []string{
			"audius.co/*",
		},
	},
	{
		endpoint: "https://backtracks.fm/oembed",
		patterns: []string{
			"backtracks.fm/*/*/e/*",
			"backtracks.fm/*/s/*/*",
			"backtracks.fm/*/*/*/*/e/*/*",
			"backtracks.fm/*",
		},
	},
	{
		endpoint: "https://balsamiq.cloud/oembed",
		patterns: []string{
			"balsamiq.cloud/*",
		},
	},
	{
		endpoint: "https://api.beams.fm/oEmbed",
		patterns: []string{
			"beams.fm/*",
		},
	},
	{
		endpoint: "https://www.beautiful.ai/api/oembed",
		patterns: []string{
			"www.beautiful.ai/*",
		},
	},
	{
		endpoint: "https://www.behance.net/services/oembed",
		patterns: []string{
			"www.behance.net/gallery/*/*",
			"www.behance.net/*/services/*/*",
		},
	},
	{
		endpoint: "http://beta.quellensuche.de/api/oembed",
		patterns: []string{
			"beta.quellensuche.de/*",
		},
	},
	{
		endpoint: "https://biqapp.net/api/oembed",
		patterns: []string{
			"biqapp.net/f/*",
			"www.biqapp.net/f/*",
		},
	},
	{
		endpoint: "https://api.bitchute.com/oembed/",
		patterns: []string{
			"bitchute.com/*",
		},
	},
	{
		endpoint: "https://blackfire.io/oembed",
		patterns: []string{
			"blackfire.io/profiles/*/graph",
			"blackfire.io/profiles/compare/*/graph",
		},
	},
	{
		endpoint: "https://blogcast.host/oembed",
		patterns: []string{
			"blogcast.host/embed/*",
			"blogcast.host/embedly/*",
		},
	},
	{
		endpoint: "https://embed.bsky.app/oembed",
		patterns: []string{
			"bsky.app/profile/*/post/*",
		},
	},
	{
		endpoint: "https://bookingmood.com/api/oembed",
		patterns: []string{
			"www.bookingmood.com/embed/*/*",
		},
	},
	{
		endpoint: "https://www.bornetube.dk/media/lasync/oembed/",
		patterns: []string{
			"www.bornetube.dk/media/*",
			"www.bornetube.dk/video/*",
		},
	},
	{
		endpoint: "https://api.boxofficebuz.com/v2/oembed",
		patterns: []string{
			"boxofficebuz.com/embed/video/*",
		},
	},
	{
		endpoint: "https://oembed.brightcove.com/",
		patterns: []string{
			"players.brightcove.net/*/*/index.html?videoId=*",
			"players.brightcove.net/*/*/index.html?playlistId=*",
			"bcove.video/*",
		},
	},
	{
		endpoint: "https://view.briovr.com/api/v1/worlds/oembed/",
		patterns: []string{
			"view.briovr.com/api/v1/worlds/oembed/*",
		},
	},
	{
		endpoint: "https://www.bumper.com/oembed/bumper",
		patterns: []string{
			"www.bumper.com/oembed/bumper",
			"www.bumper.com/oembed-s/bumper",
		},
	},
	{
		endpoint: "https://video.bunnycdn.com/OEmbed",
		patterns: []string{
			"player.mediadelivery.net/*",
			"iframe.mediadelivery.net/*",
			"video.bunnycdn.com/*",
		},
	},
	{
		endpoint: "https://buttondown.email/embed",
		patterns: []string{
			"buttondown.email/*",
		},
	},
	{
		endpoint: "https://cmc.byzart.eu/oembed/",
		patterns: []string{
			"cmc.byzart.eu/files/*",
		},
	},
	{
		endpoint: "http://cacoo.com/oembed.json",
		patterns: []string{
			"cacoo.com/diagrams/*",
		},
	},
	{
		endpoint: "https://www.canva.com/_oembed",
		patterns: []string{
			"www.canva.com/design/*/view",
		},
	},
	{
		endpoint: "https://carbon.music/oembed",
		patterns: []string{
			"carbon.music/*",
			"www.carbon.music/*",
		},
	},
	{
		endpoint: "https://minesweeper.today/api/oembed",
		patterns: []string{
			"minesweeper.today/*",
		},
	},
	{
		endpoint: "http://castmake-ai.com/api/embed",
		patterns: []string{
			"www.castmake-ai.com/c/*/episodes/*",
		},
	},
	{
		endpoint: "http://img.catbo.at/oembed.json",
		patterns: []string{
			"img.catbo.at/*",
		},
	},
	{
		endpoint: "https://api.celero.io/api/oembed",
		patterns: []string{
			"embeds.celero.io/*",
		},
	},
	{
		endpoint: "http://view.ceros.com/oembed",
		patterns: []string{
			"view.ceros.com/*",
		},
	},
	{
		endpoint: "https://www.chainflix.net/video/oembed",
		patterns: []string{
			"chainflix.net/video/*",
			"chainflix.net/video/embed/*",
			"*.chainflix.net/video/*",
			"*.chainflix.net/video/embed/*",
		},
	},
	{
		endpoint: "http://embed.chartblocks.com/1.0/oembed",
		patterns: []string{
			"public.chartblocks.com/c/*",
		},
	},
	{
		endpoint: "https://chroco.ooo/embed",
		patterns: []string{
			"chroco.ooo/mypage/*",
			"chroco.ooo/story/*",
		},
	},
	{
		endpoint: "https://www.circlezeroeight.com/api/oembed",
		patterns: []string{
			"www.circlezeroeight.com/features/*",
			"www.circlezeroeight.com/news/*",
			"www.circlezeroeight.com/sport/*",
			"www.circlezeroeight.com/style/*",
			"www.circlezeroeight.com/culture/*",
		},
	},
	{
		endpoint: "https://www.circuitlab.com/circuit/oembed/",
		patterns: []string{
			"www.circuitlab.com/circuit/*",
		},
	},
	{
		endpoint: "https://www.clipland.com/api/oembed",
		patterns: []string{
			"www.clipland.com/v/*",
		},
	},
	{
		endpoint: "https://clueso.site/api/oembed",
		patterns: []string{
			"clueso.site/*",
		},
	},
	{
		endpoint: "http://api.clyp.it/oembed/",
		patterns: []string{
			"clyp.it/*",
			"clyp.it/playlist/*",
		},
	},
	{
		endpoint: "https://app.ilovecoco.video/api/oembed.json",
		patterns: []string{
			"app.ilovecoco.video/*/embed",
		},
	},
	{
		endpoint: "https://codehs.com/api/sharedprogram/1/oembed/",
		patterns: []string{
			"codehs.com/editor/share_abacus/*",
		},
	},
	{
		endpoint: "https://codepen.io/api/oembed",
		patterns: []string{
			"codepen.io/*",
		},
	},
	{
		endpoint: "https://codepoints.net/api/v1/oembed",
		patterns: []string{
			"codepoints.net/*",
			"www.codepoints.net/*",
		},
	},
	{
		endpoint: "https://codesandbox.io/oembed",
		patterns: []string{
			"codesandbox.io/s/*",
			"codesandbox.io/embed/*",
		},
	},
	{
		endpoint: "http://www.collegehumor.com/oembed.json",
		patterns: []string{
			"www.collegehumor.com/video/*",
		},
	},
	{
		endpoint: "https://commaful.com/api/oembed/",
		patterns: []string{
			"commaful.com/play/*",
		},
	},
	{
		endpoint: "http://coub.com/api/oembed.json",
		patterns: []string{
			"coub.com/view/*",
			"coub.com/embed/*",
		},
	},
	{
		endpoint: "http://crowdranking.com/api/oembed.json",
		patterns: []string{
			"crowdranking.com/*/*",
		},
	},
	{
		endpoint: "https://crumb.sh/oembed/",
		patterns: []string{
			"crumb.sh/*",
		},
	},
	{
		endpoint: "https://gql.cueup.io/oembed",
		patterns: []string{
			"cueup.io/user/*/sounds/*",
		},
	},
	{
		endpoint: "https://api.curated.co/oembed",
		patterns: []string{
			"*.curated.co/*",
		},
	},
	{
		endpoint: "https://app.customerdb.com/embed",
		patterns: []string{
			"app.customerdb.com/share/*",
		},
	},
	{
		endpoint: "https://app.dadan.io/api/video/oembed",
		patterns: []string{
			"app.dadan.io/*",
			"stage.dadan.io/*",
		},
	},
	{
		endpoint: "https://www.dailymotion.com/services/oembed",
		patterns: []string{
			"www.dailymotion.com/video/*",
			"geo.dailymotion.com/player.html?video=*",
		},
	},
	{
		endpoint: "https://dalexni.com/oembed/",
		patterns: []string{
			"dalexni.com/i/*",
		},
	},
	{
		endpoint: "https://api.datawrapper.de/v3/oembed/",
		patterns: []string{
			"datawrapper.dwcdn.net/*",
		},
	},
	{
		endpoint: "https://app.demofly.ai/api/oembed",
		patterns: []string{
			"app.demofly.ai/s/*",
			"demofly.ai/s/*",
		},
	},
	{
		endpoint: "https://embed.deseret.com/",
		patterns: []string{
			"*.deseret.com/*",
		},
	},
	{
		endpoint: "http://backend.deviantart.com/oembed",
		patterns: []string{
			"*.deviantart.com/art/*",
			"*.deviantart.com/*#/d*",
			"fav.me/*",
			"sta.sh/*",
			"*.deviantart.com/*/art/*",
		},
	},
	{
		endpoint: "https://www.ultimedia.com/api/search/oembed",
		patterns: []string{
			"www.ultimedia.com/central/video/edit/id/*/topic_id/*/",
			"www.ultimedia.com/default/index/videogeneric/id/*/showtitle/1/viewnc/1",
			"www.ultimedia.com/default/index/videogeneric/id/*",
		},
	},
	{
		endpoint: "https://www.docdroid.net/api/oembed",
		patterns: []string{
			"*.docdroid.net/*",
			"docdro.id/*",
			"*.docdroid.com/*",
		},
	},
	{
		endpoint: "https://www.docswell.com/service/oembed",
		patterns: []string{
			"docswell.com/s/*/*",
			"www.docswell.com/s/*/*",
		},
	},
	{
		endpoint: "https://api.www.documentcloud.org/api/oembed",
		patterns: []string{
			"www.documentcloud.org/documents/*",
		},
	},
	{
		endpoint: "http://dotsub.com/services/oembed",
		patterns: []string{
			"dotsub.com/view/*",
		},
	},
	{
		endpoint: "https://dreambroker.com/channel/oembed",
		patterns: []string{
			"www.dreambroker.com/channel/*/*",
		},
	},
	{
		endpoint: "https://api.d.tube/oembed",
		patterns: []string{
			"d.tube/v/*",
		},
	},
	{
		endpoint: "https://api.echoeshq.com/oembed",
		patterns: []string{
			"app.echoeshq.com/embed/*",
		},
	},
	{
		endpoint: "https://www.edumedia-sciences.com/oembed.json",
		patterns: []string{
			"www.edumedia-sciences.com/*",
		},
	},
	{
		endpoint: "https://www.edumedia-sciences.com/oembed.xml",
		patterns: []string{
			"www.edumedia-sciences.com/*",
		},
	},
	{
		endpoint: "http://egliseinfo.catholique.fr/api/oembed",
		patterns: []string{
			"egliseinfo.catholique.fr/*",
		},
	},
	{
		endpoint: "https://elevenlabs.io/next/oembed",
		patterns: []string{
			"elevenlabs.io/*",
		},
	},
	{
		endpoint: "https://www.embases.com/api/oembed",
		patterns: []string{
			"www.embases.com/e/*",
		},
	},
	{
		endpoint: "https://embedery.com/api/oembed",
		patterns: []string{
			"embedery.com/widget/*",
		},
	},
	{
		endpoint: "https://ethfiddle.com/services/oembed/",
		patterns: []string{
			"ethfiddle.com/*",
		},
	},
	{
		endpoint: "https://evt.live/api/oembed",
		patterns: []string{
			"evt.live/*",
			"evt.live/*/*",
			"live.eventlive.pro/*",
			"live.eventlive.pro/*/*",
		},
	},
	{
		endpoint: "https://api.everviz.com/oembed",
		patterns: []string{
			"app.everviz.com/embed/*",
		},
	},
	{
		endpoint: "https://cdn.everwall.com/hubs/oembed",
		patterns: []string{
			"cdn.everwall.com/hubs/iframe/*",
		},
	},
	{
		endpoint: "https://oembed.ex.co/item",
		patterns: []string{
			"app.ex.co/stories/*",
			"www.playbuzz.com/*",
		},
	},
	{
		endpoint: "https://eyrie.io/v1/oembed",
		patterns: []string{
			"eyrie.io/board/*",
			"eyrie.io/sparkfun/*",
		},
	},
	{
		endpoint: "https://graph.facebook.com/v16.0/oembed_post",
		patterns: []string{
			"www.facebook.com/*/posts/*",
			"www.facebook.com/*/activity/*",
			"www.facebook.com/*/photos/*",
			"www.facebook.com/photo.php?fbid=*",
			"www.facebook.com/photos/*",
			"www.facebook.com/permalink.php?story_fbid=*",
			"www.facebook.com/media/set?set=*",
			"www.facebook.com/questions/*",
			"www.facebook.com/notes/*/*/*",
		},
	},
	{
		endpoint: "https://graph.facebook.com/v16.0/oembed_video",
		patterns: []string{
			"www.facebook.com/*/videos/*",
			"www.facebook.com/video.php?id=*",
			"www.facebook.com/video.php?v=*",
		},
	},
	{
		endpoint: "https://graph.facebook.com/v16.0/oembed_page",
		patterns: []string{
			"www.facebook.com/*",
		},
	},
	{
		endpoint: "https://app.getfader.com/api/oembed",
		patterns: []string{
			"app.getfader.com/projects/*/publish",
		},
	},
	{
		endpoint: "https://faithlifetv.com/api/oembed",
		patterns: []string{
			"faithlifetv.com/items/*",
			"faithlifetv.com/items/resource/*/*",
			"faithlifetv.com/media/*",
			"faithlifetv.com/media/assets/*",
			"faithlifetv.com/media/resource/*/*",
		},
	},
	{
		endpoint: "https://haus.fazen.co/api/oembed",
		patterns: []string{
			"haus.fazen.co/embed/music/*",
		},
	},
	{
		endpoint: "https://www.figma.com/api/oembed",
		patterns: []string{
			"www.figma.com/file/*",
			"www.figma.com/design/*",
			"www.figma.com/board/*",
			"www.figma.com/slides/*",
			"www.figma.com/buzz/*",
			"www.figma.com/site/*",
			"www.figma.com/make/*",
		},
	},
	{
		endpoint: "https://app.filestage.io/oembed",
		patterns: []string{
			"app.filestage.io/step/**",
		},
	},
	{
		endpoint: "https://www.fireworktv.com/oembed",
		patterns: []string{
			"*.fireworktv.com/*",
			"*.fireworktv.com/embed/*/v/*",
		},
	},
	{
		endpoint: "https://www.fite.tv/oembed",
		patterns: []string{
			"www.fite.tv/watch/*",
		},
	},
	{
		endpoint: "https://flat.io/services/oembed",
		patterns: []string{
			"flat.io/score/*",
			"*.flat.io/score/*",
		},
	},
	{
		endpoint: "https://www.flickr.com/services/oembed/",
		patterns: []string{
			"*.flickr.com/photos/*",
			"flic.kr/p/*",
			"flic.kr/s/*",
			"*.*.flickr.com/*/*",
		},
	},
	{
		endpoint: "https://app.flourish.studio/api/v1/oembed",
		patterns: []string{
			"public.flourish.studio/visualisation/*",
			"public.flourish.studio/story/*",
		},
	},
	{
		endpoint: "https://flowhub.org/o/embed",
		patterns: []string{
			"flowhub.org/f/*",
			"flowhub.org/s/*",
		},
	},
	{
		endpoint: "https://fooday.app/oembed",
		patterns: []string{
			"fooday.app/*/reviews/*",
			"fooday.app/*/spots/*",
		},
	},
	{
		endpoint: "https://forms.form-data.com/api/oembed",
		patterns: []string{
			"forms.form-data.com/*",
		},
	},
	{
		endpoint: "https://fiso.foxsports.com.au/oembed",
		patterns: []string{
			"fiso.foxsports.com.au/isomorphic-widget/*",
		},
	},
	{
		endpoint: "https://framatube.org/services/oembed",
		patterns: []string{
			"framatube.org/w/*",
		},
	},
	{
		endpoint: "https://framebuzz.com/oembed/",
		patterns: []string{
			"framebuzz.com/v/*",
		},
	},
	{
		endpoint: "https://api.framer.com/web/oembed",
		patterns: []string{
			"framer.com/share/*",
			"framer.com/embed/*",
		},
	},
	{
		endpoint: "http://api.geograph.org.uk/api/oembed",
		patterns: []string{
			"*.geograph.org.uk/*",
			"*.geograph.co.uk/*",
			"*.geograph.ie/*",
			"*.wikimedia.org/*_geograph.org.uk_*",
		},
	},
	{
		endpoint: "http://www.geograph.org.gg/api/oembed",
		patterns: []string{
			"*.geograph.org.gg/*",
			"*.geograph.org.je/*",
			"channel-islands.geograph.org/*",
			"channel-islands.geographs.org/*",
			"*.channel.geographs.org/*",
		},
	},
	{
		endpoint: "http://geo.hlipp.de/restapi.php/api/oembed",
		patterns: []string{
			"geo-en.hlipp.de/*",
			"geo.hlipp.de/*",
			"germany.geograph.org/*",
		},
	},
	{
		endpoint: "https://geometryviewer.com/oembed",
		patterns: []string{
			"geometryviewer.com/v/*",
			"www.geometryviewer.com/v/*",
		},
	},
	{
		endpoint: "http://embed.gettyimages.com/oembed",
		patterns: []string{
			"gty.im/*",
		},
	},
	{
		endpoint: "https://www.gifnote.com/services/oembed",
		patterns: []string{
			"www.gifnote.com/play/*",
		},
	},
	{
		endpoint: "https://giphy.com/services/oembed",
		patterns: []string{
			"giphy.com/gifs/*",
			"giphy.com/clips/*",
			"gph.is/*",
			"media.giphy.com/media/*/giphy.gif",
		},
	},
	{
		endpoint: "https://gloria.tv/oembed/",
		patterns: []string{
			"gloria.tv/*",
		},
	},
	{
		endpoint: "https://embed.gmetri.com/oembed/",
		patterns: []string{
			"view.gmetri.com/*",
			"*.gmetri.com/*",
		},
	},
	{
		endpoint: "https://app.gong.io/oembed",
		patterns: []string{
			"app.gong.io/call?id=*",
		},
	},
	{
		endpoint: "https://www.good-for-job.jp/api/oembed",
		patterns: []string{
			"www.good-for-job.jp/slides/*",
		},
	},
	{
		endpoint: "https://api.grain.com/_/api/oembed",
		patterns: []string{
			"grain.co/highlight/*",
			"grain.co/share/*",
			"grain.com/share/*",
		},
	},
	{
		endpoint: "https://api.luminery.com/oembed",
		patterns: []string{
			"gtchannel.com/watch/*",
		},
	},
	{
		endpoint: "https://api.gumlet.com/v1/oembed",
		patterns: []string{
			"gumlet.tv/watch/*",
			"play.gumlet.io/embed/*",
		},
	},
	{
		endpoint: "https://gw2fashions.com/fashion/oembed",
		patterns: []string{
			"gw2fashions.com/fashion/*",
		},
	},
	{
		endpoint: "https://api.gyazo.com/api/oembed",
		patterns: []string{
			"gyazo.com/*",
		},
	},
	{
		endpoint: "https://api.hash.ai/oembed",
		patterns: []string{
			"core.hash.ai/@*",
		},
	},
	{
		endpoint: "https://hearthis.at/oembed/?format=json",
		patterns: []string{
			"hearthis.at/*/*/",
			"hearthis.at/*/set/*/",
		},
	},
	{
		endpoint: "https://helenenglish.education/embed",
		patterns: []string{
			"helenenglish.education/widget*",
		},
	},
	{
		endpoint: "https://heyzine.com/api1/oembed",
		patterns: []string{
			"heyzine.com/flip-book/*",
			"*.hflip.co/*",
			"*.aflip.in/*",
		},
	},
	{
		endpoint: "https://player.hihaho.com/services/oembed",
		patterns: []string{
			"player.hihaho.com/*",
		},
	},
	{
		endpoint: "https://www.hippovideo.io/services/oembed",
		patterns: []string{
			"*.hippovideo.io/*",
		},
	},
	{
		endpoint: "https://app.hivo.com.au/api/drupal/oembed",
		patterns: []string{
			"cdn.hivo.com.au/*",
			"cdn.digital-assets.uq.edu.au/*",
			"cdn.southerndesigngroup.com/*",
			"freedom.hivocdn.com/*",
			"cdn.cockburn.wa.gov.au/*",
			"cdn.somnomed.com/*",
			"cdn.snowtunnel.com/*",
			"cdn.brenclosures.com.au/*",
		},
	},
	{
		endpoint: "https://homey.app/api/oembed/flow",
		patterns: []string{
			"homey.app/f/*",
			"homey.app/*/flow/*",
		},
	},
	{
		endpoint: "https://portal.hopvue.com/api/oembed/",
		patterns: []string{
			"*.hopvue.com/*",
		},
	},
	{
		endpoint: "http://huffduffer.com/oembed",
		patterns: []string{
			"huffduffer.com/*/*",
		},
	},
	{
		endpoint: "http://www.hulu.com/api/oembed.json",
		patterns: []string{
			"www.hulu.com/watch/*",
		},
	},
	{
		endpoint: "https://api.icosa.gallery/v1/oembed",
		patterns: []string{
			"icosa.gallery/view/*",
		},
	},
	{
		endpoint: "https://oembed.ideamapper.com/oembed",
		patterns: []string{
			"oembed.ideamapper.com/*",
		},
	},
	{
		endpoint: "https://oembed.idomoo.com/oembed",
		patterns: []string{
			"*.idomoo.com/*",
		},
	},
	{
		endpoint: "http://www.ifixit.com/Embed",
		patterns: []string{
			"www.ifixit.com/Guide/View/*",
		},
	},
	{
		endpoint: "http://www.ifttt.com/oembed/",
		patterns: []string{
			"ifttt.com/recipes/*",
		},
	},
	{
		endpoint: "https://app.ignitevideo.cloud/api/oembed",
		patterns: []string{
			"*.videocdn.net/player/*",
			"*.euvideocdn.com/player/*",
		},
	},
	{
		endpoint: "https://www.iheart.com/oembed",
		patterns: []string{
			"www.iheart.com/podcast/*/*",
		},
	},
	{
		endpoint: "https://qr.imenupro.com/api/oembed",
		patterns: []string{
			"qr.imenupro.com/*",
		},
	},
	{
		endpoint: "https://oembed.incredible.dev/oembed",
		patterns: []string{
			"incredible.dev/watch/*",
		},
	},
	{
		endpoint: "https://player.indacolive.com/services/oembed",
		patterns: []string{
			"player.indacolive.com/player/jwp/clients/*",
		},
	},
	{
		endpoint: "https://infogram.com/oembed",
		patterns: []string{
			"infogram.com/*",
		},
	},
	{
		endpoint: "https://infoveave.net/services/oembed/",
		patterns: []string{
			"*.infoveave.net/E/*",
			"*.infoveave.net/P/*",
		},
	},
	{
		endpoint: "https://www.injurymap.com/services/oembed",
		patterns: []string{
			"www.injurymap.com/exercises/*",
		},
	},
	{
		endpoint: "https://www.inoreader.com/oembed/api/",
		patterns: []string{
			"www.inoreader.com/oembed/",
		},
	},
	{
		endpoint: "http://api.inphood.com/oembed",
		patterns: []string{
			"*.inphood.com/*",
		},
	},
	{
		endpoint: "https://widgets.insighttimer.com/services/oembed",
		patterns: []string{
			"insighttimer.com/*",
		},
	},
	{
		endpoint: "https://graph.facebook.com/v16.0/instagram_oembed",
		patterns: []string{
			"instagram.com/*/p/*",
			"www.instagram.com/*/p/*",
			"instagram.com/p/*",
			"instagr.am/p/*",
			"www.instagram.com/p/*",
			"www.instagr.am/p/*",
			"instagram.com/tv/*",
			"instagr.am/tv/*",
			"www.instagram.com/tv/*",
			"www.instagr.am/tv/*",
			"www.instagram.com/reel/*",
			"instagram.com/reel/*",
			"instagr.am/reel/*",
		},
	},
	{
		endpoint: "https://www.insticator.com/oembed",
		patterns: []string{
			"ppa.insticator.com/embed-unit/*",
		},
	},
	{
		endpoint: "https://issuu.com/oembed",
		patterns: []string{
			"issuu.com/*/docs/*",
		},
	},
	{
		endpoint: "https://samay.itabtechinfosys.com/oembed/",
		patterns: []string{
			"samay.itabtechinfosys.com/*",
		},
	},
	{
		endpoint: "https://create.storage.api.itemis.io/api/embed",
		patterns: []string{
			"play.itemis.io/*",
		},
	},
	{
		endpoint: "https://api.jawafdehi.org/oembed/",
		patterns: []string{
			"jawafdehi.org/case/*",
		},
	},
	{
		endpoint: "https://api.jovian.com/oembed.json",
		patterns: []string{
			"jovian.ml/*",
			"jovian.ml/viewer*",
			"*.jovian.ml/*",
			"jovian.ai/*",
			"jovian.ai/viewer*",
			"*.jovian.ai/*",
			"jovian.com/*",
			"jovian.com/viewer*",
			"*.jovian.com/*",
		},
	},
	{
		endpoint: "https://play.juntos.live/api/oembed",
		patterns: []string{
			"play.juntos.live/solo/*",
			"play.juntos.live/host/quiz/*",
		},
	},
	{
		endpoint: "https://www.justspin.cc/api/oembed",
		patterns: []string{
			"www.justspin.cc/workouts/*",
		},
	},
	{
		endpoint: "https://tv.kakao.com/oembed",
		patterns: []string{
			"tv.kakao.com/channel/*/cliplink/*",
			"tv.kakao.com/m/channel/*/cliplink/*",
			"tv.kakao.com/channel/v/*",
			"tv.kakao.com/channel/*/livelink/*",
			"tv.kakao.com/m/channel/*/livelink/*",
			"tv.kakao.com/channel/l/*",
		},
	},
	{
		endpoint: "http://www.kickstarter.com/services/oembed",
		patterns: []string{
			"www.kickstarter.com/projects/*",
		},
	},
	{
		endpoint: "https://www.kidoju.com/api/oembed",
		patterns: []string{
			"www.kidoju.com/en/x/*/*",
			"www.kidoju.com/fr/x/*/*",
		},
	},
	{
		endpoint: "https://halaman.email/service/oembed",
		patterns: []string{
			"halaman.email/form/*",
			"aplikasi.kirim.email/form/*",
		},
	},
	{
		endpoint: "https://embed.kit.co/oembed",
		patterns: []string{
			"kit.co/*/*",
		},
	},
	{
		endpoint: "http://www.kitchenbowl.com/oembed",
		patterns: []string{
			"www.kitchenbowl.com/recipe/*",
		},
	},
	{
		endpoint: "https://api.kmdr.sh/services/oembed",
		patterns: []string{
			"app.kmdr.sh/h/*",
			"app.kmdr.sh/history/*",
		},
	},
	{
		endpoint: "https://jdr.knacki.info/oembed",
		patterns: []string{
			"jdr.knacki.info/meuh/*",
		},
	},
	{
		endpoint: "https://api.spoonacular.com/knowledge/oembed",
		patterns: []string{
			"knowledgepad.co/#/knowledge/*",
		},
	},
	{
		endpoint: "https://kommodo.ai/api/oembed",
		patterns: []string{
			"kommodo.ai/recordings/*",
			"kommodo.ai/guides/*",
		},
	},
	{
		endpoint: "https://embed.kooapp.com/services/oembed",
		patterns: []string{
			"*.kooapp.com/koo/*",
		},
	},
	{
		endpoint: "https://kubit.ai/services/oembed",
		patterns: []string{
			"kubit.ai/*",
			"*.kubit.ai/*",
		},
	},
	{
		endpoint: "https://kurozora.app/oembed",
		patterns: []string{
			"kurozora.app/episodes/*",
			"kurozora.app/songs/*",
		},
	},
	{
		endpoint: "https://api.landofassets.com/oembed",
		patterns: []string{
			"landofassets.com/*",
			"landofassets.com/*/assets",
			"landofassets.com/*/assets/*",
			"landofassets.com/*/assets/*/embed",
		},
	},
	{
		endpoint: "http://laude.org/api/oembed",
		patterns: []string{
			"laude.org/impact/*",
			"laude.org/im/*",
		},
	},
	{
		endpoint: "http://learningapps.org/oembed.php",
		patterns: []string{
			"learningapps.org/*",
		},
	},
	{
		endpoint: "https://umotion-test.univ-lemans.fr/oembed",
		patterns: []string{
			"umotion-test.univ-lemans.fr/video/*",
		},
	},
	{
		endpoint: "https://pod.univ-lille.fr/video/oembed",
		patterns: []string{
			"pod.univ-lille.fr/video/*",
		},
	},
	{
		endpoint: "https://place.line.me/oembed",
		patterns: []string{
			"place.line.me/businesses/*",
		},
	},
	{
		endpoint: "https://api.linkstackz.com/oembed",
		patterns: []string{
			"linkstackz.com/irf/*",
			"linkstackz.com/post/*",
		},
	},
	{
		endpoint: "https://livid.com/oembed",
		patterns: []string{
			"livid.com/watch/*",
		},
	},
	{
		endpoint: "https://www.loom.com/v1/oembed",
		patterns: []string{
			"loom.com/i/*",
			"loom.com/share/*",
		},
	},
	{
		endpoint: "https://embed.lottiefiles.com/oembed",
		patterns: []string{
			"lottiefiles.com/*",
			"*.lottiefiles.com/*",
			"*.lottie.host/*",
			"lottie.host/*",
		},
	},
	{
		endpoint: "https://app.ludus.one/oembed",
		patterns: []string{
			"app.ludus.one/*",
		},
	},
	{
		endpoint: "https://admin.lumiere.is/api/services/oembed",
		patterns: []string{
			"*.lumiere.is/v/*",
		},
	},
	{
		endpoint: "https://marimo.app/oembed",
		patterns: []string{
			"marimo.app/*",
		},
	},
	{
		endpoint: "http://mathembed.com/oembed",
		patterns: []string{
			"mathembed.com/latex?inputText=*",
		},
	},
	{
		endpoint: "https://my.matterport.com/api/v1/models/oembed/",
		patterns: []string{
			"matterport.com/*",
		},
	},
	{
		endpoint: "https://me.me/oembed",
		patterns: []string{
			"me.me/i/*",
		},
	},
	{
		endpoint: "https://mdstrm.com/oembed",
		patterns: []string{
			"mdstrm.com/embed/*",
			"mdstrm.com/live-stream/*",
			"mdstrm.com/image/*",
		},
	},
	{
		endpoint: "https://medienarchiv.zhdk.ch/oembed.json",
		patterns: []string{
			"medienarchiv.zhdk.ch/entries/*",
			"zhdk.medienarchiv.ch/entries/*",
		},
	},
	{
		endpoint: "https://mermaid.ink/services/oembed",
		patterns: []string{
			"mermaid.ink/img/*",
			"mermaid.ink/svg/*",
		},
	},
	{
		endpoint: "https://web.microsoftstream.com/oembed",
		patterns: []string{
			"*.microsoftstream.com/video/*",
			"*.microsoftstream.com/channel/*",
		},
	},
	{
		endpoint: "https://oembed.minervaknows.com",
		patterns: []string{
			"www.minervaknows.com/featured-recipes/*",
			"www.minervaknows.com/themes/*",
			"www.minervaknows.com/themes/*/recipes/*",
			"app.minervaknows.com/recipes/*",
			"app.minervaknows.com/recipes/*/follow",
		},
	},
	{
		endpoint: "https://miro.com/api/v1/oembed",
		patterns: []string{
			"miro.com/app/board/*",
		},
	},
	{
		endpoint: "https://miro.com/video-player/oembed",
		patterns: []string{
			"miro.com/video-player/*",
		},
	},
	{
		endpoint: "https://www.mixcloud.com/oembed/",
		patterns: []string{
			"www.mixcloud.com/*/*/",
		},
	},
	{
		endpoint: "https://mixpanel.com/api/app/embed/oembed/",
		patterns: []string{
			"mixpanel.com/*",
			"*.mixpanel.com/*",
		},
	},
	{
		endpoint: "http://api.mobypicture.com/oEmbed",
		patterns: []string{
			"www.mobypicture.com/user/*/view/*",
			"moby.to/*",
		},
	},
	{
		endpoint: "https://musicboxmaniacs.com/embed/",
		patterns: []string{
			"musicboxmaniacs.com/explore/melody/*",
		},
	},
	{
		endpoint: "https://mybeweeg.com/services/oembed",
		patterns: []string{
			"mybeweeg.com/w/*",
		},
	},
	{
		endpoint: "https://api.mysqlexplain.com/v2/oembed.json",
		patterns: []string{
			"mysqlexplain.com/explain/*",
			"embed.mysqlexplain.com/explain/*",
		},
	},
	{
		endpoint: "https://namchey.com/api/oembed",
		patterns: []string{
			"namchey.com/embeds/*",
		},
	},
	{
		endpoint: "https://www.nanoo.tv/services/oembed",
		patterns: []string{
			"*.nanoo.tv/link/*",
			"nanoo.tv/link/*",
			"*.nanoo.pro/link/*",
			"nanoo.pro/link/*",
			"media.zhdk.ch/signatur/*",
			"new.media.zhdk.ch/signatur/*",
		},
	},
	{
		endpoint: "https://api.nb.no/catalog/v1/oembed",
		patterns: []string{
			"www.nb.no/items/*",
		},
	},
	{
		endpoint: "https://naturalatlas.com/oembed.json",
		patterns: []string{
			"naturalatlas.com/*",
			"naturalatlas.com/*/*",
			"naturalatlas.com/*/*/*",
			"naturalatlas.com/*/*/*/*",
		},
	},
	{
		endpoint: "https://m.naver.com/shorts/oEmbed",
		patterns: []string{
			"naver.me/*",
			"m.naver.com/shorts/*",
		},
	},
	{
		endpoint: "https://ndla.no/oembed",
		patterns: []string{
			"ndla.no/*",
			"ndla.no/article/*",
			"ndla.no/audio/*",
			"ndla.no/concept/*",
			"ndla.no/image/*",
			"ndla.no/video/*",
		},
	},
	{
		endpoint: "https://nebula.tv/api/oembed",
		patterns: []string{
			"nebula.tv/videos/*",
		},
	},
	{
		endpoint: "https://beta.nebula.tv/api/oembed",
		patterns: []string{
			"beta.nebula.tv/videos/*",
		},
	},
	{
		endpoint: "https://cloud.needle.tools/oembed",
		patterns: []string{
			"cloud.needle.tools/-/assets/*/file",
			"cloud.needle.tools/view?file=*",
			"*.needle.run/*",
		},
	},
	{
		endpoint: "https://api.neetorecord.com/api/v1/oembed",
		patterns: []string{
			"*.neetorecord.com/watch/*",
		},
	},
	{
		endpoint: "http://www.nfb.ca/remote/services/oembed/",
		patterns: []string{
			"*.nfb.ca/film/*",
		},
	},
	{
		endpoint: "https://oembed.nopaste.ml",
		patterns: []string{
			"nopaste.ml/*",
		},
	},
	{
		endpoint: "https://api.observablehq.com/oembed",
		patterns: []string{
			"observablehq.com/@*/*",
			"observablehq.com/d/*",
			"observablehq.com/embed/*",
		},
	},
	{
		endpoint: "https://www.odds.com.au/api/oembed/",
		patterns: []string{
			"www.odds.com.au/*",
			"odds.com.au/*",
		},
	},
	{
		endpoint: "https://song.link/oembed",
		patterns: []string{
			"song.link/*",
			"album.link/*",
			"artist.link/*",
			"playlist.link/*",
			"pods.link/*",
			"mylink.page/*",
			"odesli.co/*",
		},
	},
	{
		endpoint: "https://odysee.com/$/oembed",
		patterns: []string{
			"odysee.com/*/*",
			"odysee.com/*",
		},
	},
	{
		endpoint: "http://official.fm/services/oembed.json",
		patterns: []string{
			"official.fm/tracks/*",
			"official.fm/playlists/*",
		},
	},
	{
		endpoint: "https://omniscope.me/_global_/oembed/json",
		patterns: []string{
			"omniscope.me/*",
		},
	},
	{
		endpoint: "https://omny.fm/oembed",
		patterns: []string{
			"omny.fm/shows/*",
		},
	},
	{
		endpoint: "http://orbitvu.co/service/oembed",
		patterns: []string{
			"orbitvu.co/001/*/ov3601/view",
			"orbitvu.co/001/*/ov3601/*/view",
			"orbitvu.co/001/*/ov3602/*/view",
			"orbitvu.co/001/*/2/orbittour/*/view",
			"orbitvu.co/001/*/1/2/orbittour/*/view",
		},
	},
	{
		endpoint: "https://origits.net/oembed",
		patterns: []string{
			"origits.com/v/*",
		},
	},
	{
		endpoint: "https://origits.com/oembed",
		patterns: []string{
			"origits.com/v/*",
		},
	},
	{
		endpoint: "https://outplayed.tv/oembed",
		patterns: []string{
			"outplayed.tv/media/*",
		},
	},
	{
		endpoint: "https://overflow.io/services/oembed",
		patterns: []string{
			"overflow.io/s/*",
			"overflow.io/embed/*",
		},
	},
	{
		endpoint: "https://core.oz.com/oembed",
		patterns: []string{
			"www.oz.com/*/video/*",
		},
	},
	{
		endpoint: "https://padlet.com/oembed/",
		patterns: []string{
			"padlet.com/*",
		},
	},
	{
		endpoint: "https://api-v2.pandavideo.com.br/oembed",
		patterns: []string{
			"*.tv.pandavideo.com.br/embed/?v=*",
			"*.tv.pandavideo.com.br/*/playlist.m3u8",
			"dashboard.pandavideo.com.br/#/videos/*",
		},
	},
	{
		endpoint: "https://app.parta.io/core/oembed",
		patterns: []string{
			"app.parta.io/core/embed/*",
			"*.parta.io/core/embed/*",
		},
	},
	{
		endpoint: "https://www.pastery.net/oembed",
		patterns: []string{
			"pastery.net/*",
			"www.pastery.net/*",
		},
	},
	{
		endpoint: "https://peertube.tv/services/oembed",
		patterns: []string{
			"peertube.tv/w/*",
		},
	},
	{
		endpoint: "https://api.picturelfy.com/service/oembed/",
		patterns: []string{
			"www.picturelfy.com/p/*",
		},
	},
	{
		endpoint: "https://piggy.to/oembed",
		patterns: []string{
			"piggy.to/@*/*",
			"piggy.to/view/*",
		},
	},
	{
		endpoint: "https://builder.pikasso.xyz/api/oembed",
		patterns: []string{
			"*.builder.pikasso.xyz/embed/*",
		},
	},
	{
		endpoint: "https://beta.pingvp.com.kpnis.nl/p/oembed.php",
		patterns: []string{
			"www.pingvp.com/*",
		},
	},
	{
		endpoint: "https://tools.pinpoll.com/oembed",
		patterns: []string{
			"tools.pinpoll.com/embed/*",
		},
	},
	{
		endpoint: "https://www.pinterest.com/oembed.json",
		patterns: []string{
			"www.pinterest.com/*",
		},
	},
	{
		endpoint: "https://player.pitchhub.com/en/public/oembed",
		patterns: []string{
			"player.pitchhub.com/en/public/player/*",
		},
	},
	{
		endpoint: "https://store.pixdor.com/oembed",
		patterns: []string{
			"store.pixdor.com/place-marker-widget/*/show",
			"store.pixdor.com/map/*/show",
		},
	},
	{
		endpoint: "https://plinth.it/model-viewer/oembed",
		patterns: []string{
			"plinth.it/model-viewer/*/*",
		},
	},
	{
		endpoint: "https://app.plusdocs.com/oembed",
		patterns: []string{
			"app.plusdocs.com/*/snapshots/*",
			"app.plusdocs.com/*/pages/edit/*",
			"app.plusdocs.com/*/pages/share/*",
		},
	},
	{
		endpoint: "https://api.podbean.com/v1/oembed",
		patterns: []string{
			"*.podbean.com/e/*",
		},
	},
	{
		endpoint: "http://polldaddy.com/oembed/",
		patterns: []string{
			"*.polldaddy.com/s/*",
			"*.polldaddy.com/poll/*",
			"*.polldaddy.com/ratings/*",
		},
	},
	{
		endpoint: "https://api.portfolium.com/oembed",
		patterns: []string{
			"portfolium.com/entry/*",
		},
	},
	{
		endpoint: "https://gateway.cobalt.run/present/decks/oembed",
		patterns: []string{
			"present.do/decks/*",
		},
	},
	{
		endpoint: "https://prezi.com/v/oembed",
		patterns: []string{
			"prezi.com/v/*",
			"*.prezi.com/v/*",
		},
	},
	{
		endpoint: "https://programmingly.dev/api/oembed",
		patterns: []string{
			"programmingly.dev/snippets/*",
		},
	},
	{
		endpoint: "https://qtpi.gg/fashion/oembed",
		patterns: []string{
			"qtpi.gg/fashion/*",
		},
	},
	{
		endpoint: "https://web.quartr.com/api/oembed",
		patterns: []string{
			"quartr.com/*",
			"web.quartr.com/*",
		},
	},
	{
		endpoint: "http://quellensuche.de/api/oembed",
		patterns: []string{
			"quellensuche.de/*",
		},
	},
	{
		endpoint: "http://www.quiz.biz/api/oembed",
		patterns: []string{
			"www.quiz.biz/quizz-*.html",
		},
	},
	{
		endpoint: "http://www.quizz.biz/api/oembed",
		patterns: []string{
			"www.quizz.biz/quizz-*.html",
		},
	},
	{
		endpoint: "https://oembed.radiopublic.com/oembed",
		patterns: []string{
			"play.radiopublic.com/*",
			"radiopublic.com/*",
			"www.radiopublic.com/*",
			"*.radiopublic.com/*",
		},
	},
	{
		endpoint: "https://pub.raindrop.io/api/oembed",
		patterns: []string{
			"raindrop.io/*",
			"raindrop.io/*/*",
			"raindrop.io/*/*/*",
			"raindrop.io/*/*/*/*",
		},
	},
	{
		endpoint: "https://animatron.com/oembed",
		patterns: []string{
			"www.rcvis.com/v/*",
			"www.rcvis.com/visualize=*",
			"www.rcvis.com/ve/*",
			"www.rcvis.com/visualizeEmbedded=*",
		},
	},
	{
		endpoint: "https://www.reddit.com/oembed",
		patterns: []string{
			"reddit.com/r/*/comments/*/*",
			"www.reddit.com/r/*/comments/*/*",
		},
	},
	{
		endpoint: "https://redlof-medien.de/wp-json/oembed/1.0/embed",
		patterns: []string{
			"redlof-medien.de/*",
			"www.redlof-medien.de/*",
		},
	},
	{
		endpoint: "https://api.wexcreator.com/oembed/",
		patterns: []string{
			"show.wexcreator.com/*",
			"showroom.redlof-medien.de/*",
		},
	},
	{
		endpoint: "http://publisher.releasewire.com/oembed/",
		patterns: []string{
			"rwire.com/*",
		},
	},
	{
		endpoint: "https://replit.com/data/oembed",
		patterns: []string{
			"repl.it/@*/*",
			"replit.com/@*/*",
		},
	},
	{
		endpoint: "https://www.reverbnation.com/oembed",
		patterns: []string{
			"www.reverbnation.com/*",
			"www.reverbnation.com/*/songs/*",
		},
	},
	{
		endpoint: "https://risky.biz/oembed",
		patterns: []string{
			"risky.biz/*",
		},
	},
	{
		endpoint: "http://roomshare.jp/en/oembed.json",
		patterns: []string{
			"roomshare.jp/post/*",
			"roomshare.jp/en/post/*",
		},
	},
	{
		endpoint: "https://roosterteeth.com/oembed",
		patterns: []string{
			"roosterteeth.com/*",
		},
	},
	{
		endpoint: "https://rumble.com/api/Media/oembed.json",
		patterns: []string{
			"rumble.com/*",
			"rumble.com/shorts/*",
		},
	},
	{
		endpoint: "https://embed.runkit.com/oembed",
		patterns: []string{
			"embed.runkit.com/*,",
		},
	},
	{
		endpoint: "https://api.rushes.cc/oembed",
		patterns: []string{
			"www.rushes.cc/video/*",
			"www.rushes.cc/embed/*",
			"rushes.cc/video/*",
			"rushes.cc/embed/*",
		},
	},
	{
		endpoint: "https://app2.sagenverse.com/oembed",
		patterns: []string{
			"app2.sagenverse.com/embed/*",
		},
	},
	{
		endpoint: "https://octopus.saooti.com/oembed",
		patterns: []string{
			"octopus.saooti.com/main/pub/podcast/*",
		},
	},
	{
		endpoint: "http://videos.sapo.pt/oembed",
		patterns: []string{
			"videos.sapo.pt/*",
		},
	},
	{
		endpoint: "https://www.satcat.com/api/sats/oembed",
		patterns: []string{
			"www.satcat.com/sats/*",
		},
	},
	{
		endpoint: "https://api.satoplayer.com/players/oembed",
		patterns: []string{
			"api.satoplayer.com/players/embed/*",
		},
	},
	{
		endpoint: "https://sbedit.net/oembed/",
		patterns: []string{
			"sbedit.net/*",
		},
	},
	{
		endpoint: "https://getscenes.com/oembed",
		patterns: []string{
			"getscenes.com/e/*",
			"getscenes.com/event/*",
		},
	},
	{
		endpoint: "https://api.screen9.com/oembed",
		patterns: []string{
			"console.screen9.com/*",
			"*.screen9.tv/*",
		},
	},
	{
		endpoint: "https://api.screencast.com/external/oembed",
		patterns: []string{
			"www.screencast.com/*",
		},
	},
	{
		endpoint: "http://www.screenr.com/api/oembed.json",
		patterns: []string{
			"www.screenr.com/*/",
		},
	},
	{
		endpoint: "https://scribblemaps.com/api/services/oembed.json",
		patterns: []string{
			"www.scribblemaps.com/maps/view/*",
			"scribblemaps.com/maps/view/*",
		},
	},
	{
		endpoint: "http://www.scribd.com/services/oembed/",
		patterns: []string{
			"www.scribd.com/doc/*",
		},
	},
	{
		endpoint: "https://embed.sendtonews.com/services/oembed",
		patterns: []string{
			"embed.sendtonews.com/oembed/*",
		},
	},
	{
		endpoint: "https://shared-file-kappa.vercel.app/file/api/oembed",
		patterns: []string{
			"shared-file-kappa.vercel.app/file/*",
		},
	},
	{
		endpoint: "https://shopshare.tv/api/shopcast/oembed",
		patterns: []string{
			"shopshare.tv/shopboard/*",
			"shopshare.tv/shopcast/*",
		},
	},
	{
		endpoint: "https://www.shortnote.jp/oembed/",
		patterns: []string{
			"www.shortnote.jp/view/notes/*",
		},
	},
	{
		endpoint: "http://shoudio.com/api/oembed",
		patterns: []string{
			"shoudio.com/*",
			"shoud.io/*",
		},
	},
	{
		endpoint: "https://api.getshow.io/oembed.json",
		patterns: []string{
			"app.getshow.io/iframe/*",
			"*.getshow.io/share/*",
		},
	},
	{
		endpoint: "https://showtheway.io/oembed",
		patterns: []string{
			"showtheway.io/to/*",
		},
	},
	{
		endpoint: "https://simplecast.com/oembed",
		patterns: []string{
			"simplecast.com/s/*",
		},
	},
	{
		endpoint: "https://onsizzle.com/oembed",
		patterns: []string{
			"onsizzle.com/i/*",
		},
	},
	{
		endpoint: "https://graphql.sketch.cloud/embed/oembed",
		patterns: []string{
			"www.sketch.com/s/*",
			"www.sketch.com/preview/*",
		},
	},
	{
		endpoint: "http://sketchfab.com/oembed",
		patterns: []string{
			"sketchfab.com/*models/*",
			"sketchfab.com/*/folders/*",
		},
	},
	{
		endpoint: "https://www.skoletube.dk/media/lasync/oembed/",
		patterns: []string{
			"www.skoletube.dk/media/*",
			"www.skoletube.dk/video/*",
			"www.studietube.dk/media/*",
			"www.studietube.dk/video/*",
		},
	},
	{
		endpoint: "https://www.slideshare.net/api/oembed/2",
		patterns: []string{
			"www.slideshare.net/*/*",
			"fr.slideshare.net/*/*",
			"de.slideshare.net/*/*",
			"es.slideshare.net/*/*",
			"pt.slideshare.net/*/*",
		},
	},
	{
		endpoint: "https://smashnotes.com/services/oembed",
		patterns: []string{
			"smashnotes.com/p/*",
			"smashnotes.com/p/*/e/* - smashnotes.com/p/*/e/*/s/*",
		},
	},
	{
		endpoint: "https://open.smeme.com/api/oembed",
		patterns: []string{
			"open.smeme.com/*",
		},
	},
	{
		endpoint: "https://www.smrthi.com/api/oembed",
		patterns: []string{
			"www.smrthi.com/book/*",
		},
	},
	{
		endpoint: "https://api.smugmug.com/services/oembed/",
		patterns: []string{
			"*.smugmug.com/*",
		},
	},
	{
		endpoint: "https://www.socialexplorer.com/services/oembed/",
		patterns: []string{
			"www.socialexplorer.com/*/explore",
			"www.socialexplorer.com/*/view",
			"www.socialexplorer.com/*/edit",
			"www.socialexplorer.com/*/embed",
		},
	},
	{
		endpoint: "https://openapi.sooplive.com/oembed/embedinfo",
		patterns: []string{
			"vod.sooplive.com/player/",
			"v.afree.ca/ST/",
			"vod.sooplive.com/ST/",
			"vod.sooplive.com/PLAYER/STATION/",
			"play.sooplive.com/",
		},
	},
	{
		endpoint: "https://soundcloud.com/oembed",
		patterns: []string{
			"soundcloud.com/*",
			"on.soundcloud.com/*",
			"soundcloud.app.goog.gl/*",
		},
	},
	{
		endpoint: "https://speakerdeck.com/oembed.json",
		patterns: []string{
			"speakerdeck.com/*/*",
		},
	},
	{
		endpoint: "https://open.spotify.com/oembed",
		patterns: []string{
			"open.spotify.com/*",
			"spotify:*",
			"spotify.link/*",
		},
	},
	{
		endpoint: "https://api.spotlightr.com/getOEmbed",
		patterns: []string{
			"*.spotlightr.com/watch/*",
			"*.spotlightr.com/publish/*",
			"*.cdn.spotlightr.com/watch/*",
			"*.cdn.spotlightr.com/publish/*",
		},
	},
	{
		endpoint: "https://api.spreaker.com/oembed",
		patterns: []string{
			"*.spreaker.com/*",
		},
	},
	{
		endpoint: "http://sproutvideo.com/oembed.json",
		patterns: []string{
			"sproutvideo.com/videos/*",
			"*.vids.io/videos/*",
		},
	},
	{
		endpoint: "https://api.spyke.social/embed/oembed",
		patterns: []string{
			"spyke.social/p/*",
			"spyke.social/u/*",
			"spyke.social/g/*",
			"spyke.social/c/*",
			"www.spyke.social/p/*",
			"www.spyke.social/u/*",
			"www.spyke.social/g/*",
			"www.spyke.social/c/*",
		},
	},
	{
		endpoint: "https://purl.stanford.edu/embed.json",
		patterns: []string{
			"purl.stanford.edu/*",
		},
	},
	{
		endpoint: "https://api.streamable.com/oembed.json",
		patterns: []string{
			"streamable.com/*",
		},
	},
	{
		endpoint: "https://streamio.com/api/v1/oembed",
		patterns: []string{
			"s3m.io/*",
			"23m.io/*",
		},
	},
	{
		endpoint: "https://subscribi.io/api/oembed",
		patterns: []string{
			"subscribi.io/api/oembed*",
		},
	},
	{
		endpoint: "https://www.sudomemo.net/oembed",
		patterns: []string{
			"www.sudomemo.net/watch/*",
			"archive.sudomemo.net/watch/*",
			"flipnot.es/*",
		},
	},
	{
		endpoint: "https://supercut.ai/oembed",
		patterns: []string{
			"supercut.ai/share/*",
		},
	},
	{
		endpoint: "https://www.sutori.com/api/oembed",
		patterns: []string{
			"www.sutori.com/story/*",
		},
	},
	{
		endpoint: "https://sway.com/api/v1.0/oembed",
		patterns: []string{
			"sway.com/*",
			"www.sway.com/*",
		},
	},
	{
		endpoint: "https://sway.office.com/api/v1.0/oembed",
		patterns: []string{
			"sway.office.com/*",
		},
	},
	{
		endpoint: "https://69jr5v75rc.execute-api.eu-west-1.amazonaws.com/prod/v2/oembed",
		patterns: []string{
			"share.synthesia.io/*",
		},
	},
	{
		endpoint: "https://techpostcast.com/oembed/",
		patterns: []string{
			"techpostcast.com/headline-topic-programs/*",
		},
	},
	{
		endpoint: "https://www.ted.com/services/v1/oembed.json",
		patterns: []string{
			"ted.com/talks/*",
			"www.ted.com/talks/*",
		},
	},
	{
		endpoint: "https://www.tella.tv/api/oembed",
		patterns: []string{
			"www.tella.tv/video/*",
			"tella.video/*",
		},
	},
	{
		endpoint: "https://hubspot-media-bridge.thedamconsultants.com/oembed/",
		patterns: []string{
			"hubspot-media-bridge.thedamconsultants.com/*",
		},
	},
	{
		endpoint: "https://www.nytimes.com/svc/oembed/json/",
		patterns: []string{
			"www.nytimes.com/svc/oembed",
			"nytimes.com/*",
			"*.nytimes.com/*",
		},
	},
	{
		endpoint: "https://theysaidso.com/extensions/oembed/",
		patterns: []string{
			"theysaidso.com/image/*",
		},
	},
	{
		endpoint: "https://www.tickcounter.com/oembed",
		patterns: []string{
			"www.tickcounter.com/widget/*",
			"www.tickcounter.com/countdown/*",
			"www.tickcounter.com/countup/*",
			"www.tickcounter.com/ticker/*",
			"www.tickcounter.com/clock/*",
			"www.tickcounter.com/worldclock/*",
			"www.tickcounter.com/embed/*",
			"www.tickcounter.com/full/*",
		},
	},
	{
		endpoint: "https://www.tiktok.com/oembed",
		patterns: []string{
			"www.tiktok.com/*",
			"www.tiktok.com/*/video/*",
		},
	},
	{
		endpoint: "https://tksn.me/api/oembed/",
		patterns: []string{
			"tksn.me/*",
			"*.tksn.me/*",
		},
	},
	{
		endpoint: "https://tonicaudio.com/oembed",
		patterns: []string{
			"tonicaudio.com/take/*",
			"tonicaudio.com/song/*",
			"tnic.io/song/*",
			"tnic.io/take/*",
		},
	},
	{
		endpoint: "https://widget.toornament.com/oembed",
		patterns: []string{
			"www.toornament.com/tournaments/*/information",
			"www.toornament.com/tournaments/*/registration/",
			"www.toornament.com/tournaments/*/matches/schedule",
			"www.toornament.com/tournaments/*/stages/*/",
		},
	},
	{
		endpoint: "http://www.topy.se/oembed/",
		patterns: []string{
			"www.topy.se/image/*",
		},
	},
	{
		endpoint: "https://app-test.totango.com/oembed",
		patterns: []string{
			"app-test.totango.com/*",
		},
	},
	{
		endpoint: "https://trackspace.upitup.com/oembed",
		patterns: []string{
			"trackspace.upitup.com/*",
		},
	},
	{
		endpoint: "https://trinitymedia.ai/services/oembed",
		patterns: []string{
			"trinitymedia.ai/player/*",
			"trinitymedia.ai/player/*/*",
			"trinitymedia.ai/player/*/*/*",
		},
	},
	{
		endpoint: "https://trycli.com/api/oembed",
		patterns: []string{
			"trycli.com/e/*",
			"trycli.com/*/*",
		},
	},
	{
		endpoint: "https://www.tumblr.com/oembed/1.0",
		patterns: []string{
			"*.tumblr.com/post/*",
		},
	},
	{
		endpoint: "https://www.tuxx.be/services/oembed",
		patterns: []string{
			"www.tuxx.be/*",
		},
	},
	{
		endpoint: "https://play.tvcf.co.kr/rest/oembed",
		patterns: []string{
			"play.tvcf.co.kr/*",
			"*.tvcf.co.kr/*",
		},
	},
	{
		endpoint: "https://twinmotion.unrealengine.com/oembed",
		patterns: []string{
			"twinmotion.unrealengine.com/presentation/*",
			"twinmotion.unrealengine.com/panorama/*",
		},
	},
	{
		endpoint: "https://publish.twitter.com/oembed",
		patterns: []string{
			"twitter.com/*",
			"twitter.com/*/status/*",
			"*.twitter.com/*/status/*",
		},
	},
	{
		endpoint: "https://play.typecast.ai/oembed",
		patterns: []string{
			"play.typecast.ai/s/*",
			"play.typecast.ai/e/*",
			"play.typecast.ai/*",
		},
	},
	{
		endpoint: "https://typlog.com/oembed",
		patterns: []string{
			"typlog.com*",
		},
	},
	{
		endpoint: "https://uapod.univ-antilles.fr/oembed",
		patterns: []string{
			"uapod.univ-antilles.fr/video/*",
		},
	},
	{
		endpoint: "https://map.cam.ac.uk/oembed/",
		patterns: []string{
			"map.cam.ac.uk/*",
		},
	},
	{
		endpoint: "https://mediatheque.univ-paris1.fr/oembed",
		patterns: []string{
			"mediatheque.univ-paris1.fr/video/*",
		},
	},
	{
		endpoint: "https://pod.u-pec.fr/oembed",
		patterns: []string{
			"pod.u-pec.fr/video/*",
		},
	},
	{
		endpoint: "http://www.ustream.tv/oembed",
		patterns: []string{
			"*.ustream.tv/*",
			"*.ustream.com/*",
		},
	},
	{
		endpoint: "https://app.ustudio.com/api/v2/oembed",
		patterns: []string{
			"*.ustudio.com/embed/*",
			"*.ustudio.com/embed/*/*",
		},
	},
	{
		endpoint: "https://api.veer.tv/oembed",
		patterns: []string{
			"veer.tv/videos/*",
		},
	},
	{
		endpoint: "https://api.veervr.tv/oembed",
		patterns: []string{
			"veervr.tv/videos/*",
		},
	},
	{
		endpoint: "https://www.vevo.com/oembed",
		patterns: []string{
			"www.vevo.com/*",
		},
	},
	{
		endpoint: "https://videfit.com/oembed",
		patterns: []string{
			"videfit.com/videos/*",
		},
	},
	{
		endpoint: "https://vidmount.com/oembed",
		patterns: []string{
			"vidmount.com/*",
		},
	},
	{
		endpoint: "https://api.vidyard.com/dashboard/v1.1/oembed",
		patterns: []string{
			"*.vidyard.com/*",
			"*.hubs.vidyard.com/*",
		},
	},
	{
		endpoint: "https://vimeo.com/api/oembed.json",
		patterns: []string{
			"vimeo.com/*",
			"vimeo.com/album/*/video/*",
			"vimeo.com/channels/*/*",
			"vimeo.com/groups/*/videos/*",
			"vimeo.com/ondemand/*/*",
			"player.vimeo.com/video/*",
			"vimeo.com/event/*/*",
		},
	},
	{
		endpoint: "https://play.viostream.com/oembed",
		patterns: []string{
			"share.viostream.com/*",
		},
	},
	{
		endpoint: "https://www.viously.com/oembed",
		patterns: []string{
			"www.viously.com/*/*",
		},
	},
	{
		endpoint: "https://vizdom.dev/api/v1/oembed",
		patterns: []string{
			"vizdom.dev/link/*",
		},
	},
	{
		endpoint: "https://vizydrop.com/oembed",
		patterns: []string{
			"vizydrop.com/shared/*",
		},
	},
	{
		endpoint: "https://vlipsy.com/oembed",
		patterns: []string{
			"vlipsy.com/*",
		},
	},
	{
		endpoint: "https://www.vlive.tv/oembed",
		patterns: []string{
			"www.vlive.tv/video/*",
		},
	},
	{
		endpoint: "https://embed.vouchfor.com/v1/oembed",
		patterns: []string{
			"*.vouchfor.com/*",
		},
	},
	{
		endpoint: "https://data.voxsnap.com/oembed",
		patterns: []string{
			"article.voxsnap.com/*/*",
		},
	},
	{
		endpoint: "https://waltrack.net/oembed",
		patterns: []string{
			"waltrack.net/product/*",
		},
	},
	{
		endpoint: "https://embed.wave.video/oembed",
		patterns: []string{
			"watch.wave.video/*",
			"embed.wave.video/*",
		},
	},
	{
		endpoint: "https://www.web3isgoinggreat.com/api/oembed",
		patterns: []string{
			"www.web3isgoinggreat.com/?id=*",
			"www.web3isgoinggreat.com/single/*",
			"www.web3isgoinggreat.com/embed/*",
		},
	},
	{
		endpoint: "https://webcrumbs.dev/oembed",
		patterns: []string{
			"plugins.webcrumbs.dev/*",
		},
	},
	{
		endpoint: "https://play.wecandeo.com/oembed/",
		patterns: []string{
			"play.wecandeo.com/video/v/*",
		},
	},
	{
		endpoint: "https://www.wewtalk.com/api/oembed",
		patterns: []string{
			"www.wewtalk.com/voice/*",
			"wewtalk.com/voice/*",
		},
	},
	{
		endpoint: "https://whimsical.com/api/oembed",
		patterns: []string{
			"whimsical.com/*",
			"whimsical.com/*/*",
		},
	},
	{
		endpoint: "https://fast.wistia.com/oembed.json",
		patterns: []string{
			"fast.wistia.com/embed/iframe/*",
			"fast.wistia.com/embed/playlists/*",
			"*.wistia.com/medias/*",
		},
	},
	{
		endpoint: "https://app.wizer.me/api/oembed.json",
		patterns: []string{
			"*.wizer.me/learn/*",
			"*.wizer.me/preview/*",
		},
	},
	{
		endpoint: "https://wokwi.com/api/oembed",
		patterns: []string{
			"wokwi.com/share/*",
		},
	},
	{
		endpoint: "https://www.wolframcloud.com/oembed",
		patterns: []string{
			"*.wolframcloud.com/*",
		},
	},
	{
		endpoint: "http://public-api.wordpress.com/oembed/",
		patterns: []string{
			"wordpress.com/*",
			"*.wordpress.com/*",
			"*.*.wordpress.com/*",
			"wp.me/*",
		},
	},
	{
		endpoint: "https://publish.x.com/oembed",
		patterns: []string{
			"x.com/*",
			"x.com/*/status/*",
			"*.x.com/*/status/*",
		},
	},
	{
		endpoint: "https://www.youtube.com/oembed",
		patterns: []string{
			"*.youtube.com/watch*",
			"*.youtube.com/v/*",
			"youtu.be/*",
			"*.youtube.com/playlist?list=*",
			"youtube.com/playlist?list=*",
			"*.youtube.com/shorts*",
			"youtube.com/shorts*",
			"*.youtube.com/embed/*",
			"*.youtube.com/live*",
			"youtube.com/live*",
		},
	},
	{
		endpoint: "https://www.yumpu.com/services/oembed",
		patterns: []string{
			"www.yumpu.com/*/document/view/*/*",
		},
	},
	{
		endpoint: "https://app.zeplin.io/embed",
		patterns: []string{
			"app.zeplin.io/project/*/screen/*",
			"app.zeplin.io/project/*/screen/*/version/*",
			"app.zeplin.io/project/*/styleguide/components?coid=*",
			"app.zeplin.io/styleguide/*/components?coid=*",
		},
	},
	{
		endpoint: "https://app.zingsoft.com/oembed",
		patterns: []string{
			"app.zingsoft.com/embed/*",
			"app.zingsoft.com/view/*",
		},
	},
	{
		endpoint: "https://api.znipe.tv/v3/oembed/",
		patterns: []string{
			"*.znipe.tv/*",
		},
	},
	{
		endpoint: "https://srv2.zoomable.ca/oembed",
		patterns: []string{
			"srv2.zoomable.ca/viewer.php*",
		},
	},
}

// matchOEmbedProvider searches the bundled oEmbed provider registry for a
// matching endpoint URL, returning "" when no provider matches rawURL.
func matchOEmbedProvider(rawURL string) string {
	lower := strings.ToLower(rawURL)
	var withoutScheme string
	switch {
	case strings.HasPrefix(lower, "https://"):
		withoutScheme = rawURL[len("https://"):]
	case strings.HasPrefix(lower, "http://"):
		withoutScheme = rawURL[len("http://"):]
	default:
		return ""
	}
	for _, p := range oembedProviders {
		for _, pat := range p.patterns {
			if matchWildcardFold(pat, withoutScheme) {
				return p.endpoint
			}
		}
	}
	return ""
}
