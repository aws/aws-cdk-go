package awsmedialive


// The configuration of the output group.
//
// The parent of this entity is OutputGroup.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   outputGroupSettingsProperty := &OutputGroupSettingsProperty{
//   	ArchiveGroupSettings: &ArchiveGroupSettingsProperty{
//   		ArchiveCdnSettings: &ArchiveCdnSettingsProperty{
//   			ArchiveS3Settings: &ArchiveS3SettingsProperty{
//   				CannedAcl: jsii.String("cannedAcl"),
//   			},
//   		},
//   		Destination: &OutputLocationRefProperty{
//   			DestinationRefId: jsii.String("destinationRefId"),
//   		},
//   		RolloverInterval: jsii.Number(123),
//   	},
//   	CmafIngestGroupSettings: &CmafIngestGroupSettingsProperty{
//   		AdditionalDestinations: &[]interface{}{
//   			&AdditionalDestinationsProperty{
//   				Destination: &OutputLocationRefProperty{
//   					DestinationRefId: jsii.String("destinationRefId"),
//   				},
//   			},
//   		},
//   		CaptionLanguageMappings: &[]interface{}{
//   			&CmafIngestCaptionLanguageMappingProperty{
//   				CaptionChannel: jsii.Number(123),
//   				LanguageCode: jsii.String("languageCode"),
//   			},
//   		},
//   		Destination: &OutputLocationRefProperty{
//   			DestinationRefId: jsii.String("destinationRefId"),
//   		},
//   		Id3Behavior: jsii.String("id3Behavior"),
//   		Id3NameModifier: jsii.String("id3NameModifier"),
//   		KlvBehavior: jsii.String("klvBehavior"),
//   		KlvNameModifier: jsii.String("klvNameModifier"),
//   		NielsenId3Behavior: jsii.String("nielsenId3Behavior"),
//   		NielsenId3NameModifier: jsii.String("nielsenId3NameModifier"),
//   		Scte35NameModifier: jsii.String("scte35NameModifier"),
//   		Scte35Type: jsii.String("scte35Type"),
//   		SegmentLength: jsii.Number(123),
//   		SegmentLengthUnits: jsii.String("segmentLengthUnits"),
//   		SendDelayMs: jsii.Number(123),
//   		TimedMetadataId3Frame: jsii.String("timedMetadataId3Frame"),
//   		TimedMetadataId3Period: jsii.Number(123),
//   		TimedMetadataPassthrough: jsii.String("timedMetadataPassthrough"),
//   		WatermarkingSettings: &CmafIngestWatermarkingSettingsProperty{
//   			CmafIngestAbWatermarkerIrdetoSettings: &CmafIngestMediaPackageV2AbWatermarkerIrdetoSettingsProperty{
//   				AdditionalDestinationsAlternateDestinations: &[]interface{}{
//   					&OutputLocationRefProperty{
//   						DestinationRefId: jsii.String("destinationRefId"),
//   					},
//   				},
//   				AlternateDestination: &OutputLocationRefProperty{
//   					DestinationRefId: jsii.String("destinationRefId"),
//   				},
//   				CustomProfile: &AbWatermarkingCustomProfileProperty{
//   					EmbeddingFrequency: jsii.Number(123),
//   					SceneCut: jsii.Number(123),
//   					TargetPsnr: jsii.Number(123),
//   				},
//   				License: jsii.String("license"),
//   				OperatorId: jsii.Number(123),
//   				PolyPeriod: jsii.Number(123),
//   				Profile: jsii.String("profile"),
//   				WatermarkIdLength: jsii.String("watermarkIdLength"),
//   			},
//   		},
//   	},
//   	FrameCaptureGroupSettings: &FrameCaptureGroupSettingsProperty{
//   		Destination: &OutputLocationRefProperty{
//   			DestinationRefId: jsii.String("destinationRefId"),
//   		},
//   		FrameCaptureCdnSettings: &FrameCaptureCdnSettingsProperty{
//   			FrameCaptureS3Settings: &FrameCaptureS3SettingsProperty{
//   				CannedAcl: jsii.String("cannedAcl"),
//   			},
//   		},
//   	},
//   	HlsGroupSettings: &HlsGroupSettingsProperty{
//   		AdMarkers: &[]*string{
//   			jsii.String("adMarkers"),
//   		},
//   		BaseUrlContent: jsii.String("baseUrlContent"),
//   		BaseUrlContent1: jsii.String("baseUrlContent1"),
//   		BaseUrlManifest: jsii.String("baseUrlManifest"),
//   		BaseUrlManifest1: jsii.String("baseUrlManifest1"),
//   		CaptionLanguageMappings: &[]interface{}{
//   			&CaptionLanguageMappingProperty{
//   				CaptionChannel: jsii.Number(123),
//   				LanguageCode: jsii.String("languageCode"),
//   				LanguageDescription: jsii.String("languageDescription"),
//   			},
//   		},
//   		CaptionLanguageSetting: jsii.String("captionLanguageSetting"),
//   		ClientCache: jsii.String("clientCache"),
//   		CodecSpecification: jsii.String("codecSpecification"),
//   		ConstantIv: jsii.String("constantIv"),
//   		Destination: &OutputLocationRefProperty{
//   			DestinationRefId: jsii.String("destinationRefId"),
//   		},
//   		DirectoryStructure: jsii.String("directoryStructure"),
//   		DiscontinuityTags: jsii.String("discontinuityTags"),
//   		EncryptionType: jsii.String("encryptionType"),
//   		HlsCdnSettings: &HlsCdnSettingsProperty{
//   			HlsAkamaiSettings: &HlsAkamaiSettingsProperty{
//   				ConnectionRetryInterval: jsii.Number(123),
//   				FilecacheDuration: jsii.Number(123),
//   				HttpTransferMode: jsii.String("httpTransferMode"),
//   				NumRetries: jsii.Number(123),
//   				RestartDelay: jsii.Number(123),
//   				Salt: jsii.String("salt"),
//   				Token: jsii.String("token"),
//   			},
//   			HlsBasicPutSettings: &HlsBasicPutSettingsProperty{
//   				ConnectionRetryInterval: jsii.Number(123),
//   				FilecacheDuration: jsii.Number(123),
//   				NumRetries: jsii.Number(123),
//   				RestartDelay: jsii.Number(123),
//   			},
//   			HlsMediaStoreSettings: &HlsMediaStoreSettingsProperty{
//   				ConnectionRetryInterval: jsii.Number(123),
//   				FilecacheDuration: jsii.Number(123),
//   				MediaStoreStorageClass: jsii.String("mediaStoreStorageClass"),
//   				NumRetries: jsii.Number(123),
//   				RestartDelay: jsii.Number(123),
//   			},
//   			HlsS3Settings: &HlsS3SettingsProperty{
//   				CannedAcl: jsii.String("cannedAcl"),
//   			},
//   			HlsWebdavSettings: &HlsWebdavSettingsProperty{
//   				ConnectionRetryInterval: jsii.Number(123),
//   				FilecacheDuration: jsii.Number(123),
//   				HttpTransferMode: jsii.String("httpTransferMode"),
//   				NumRetries: jsii.Number(123),
//   				RestartDelay: jsii.Number(123),
//   			},
//   		},
//   		HlsId3SegmentTagging: jsii.String("hlsId3SegmentTagging"),
//   		IFrameOnlyPlaylists: jsii.String("iFrameOnlyPlaylists"),
//   		IncompleteSegmentBehavior: jsii.String("incompleteSegmentBehavior"),
//   		IndexNSegments: jsii.Number(123),
//   		InputLossAction: jsii.String("inputLossAction"),
//   		IvInManifest: jsii.String("ivInManifest"),
//   		IvSource: jsii.String("ivSource"),
//   		KeepSegments: jsii.Number(123),
//   		KeyFormat: jsii.String("keyFormat"),
//   		KeyFormatVersions: jsii.String("keyFormatVersions"),
//   		KeyProviderSettings: &KeyProviderSettingsProperty{
//   			StaticKeySettings: &StaticKeySettingsProperty{
//   				KeyProviderServer: &InputLocationProperty{
//   					PasswordParam: jsii.String("passwordParam"),
//   					Uri: jsii.String("uri"),
//   					Username: jsii.String("username"),
//   				},
//   				StaticKeyValue: jsii.String("staticKeyValue"),
//   			},
//   		},
//   		ManifestCompression: jsii.String("manifestCompression"),
//   		ManifestDurationFormat: jsii.String("manifestDurationFormat"),
//   		MinSegmentLength: jsii.Number(123),
//   		Mode: jsii.String("mode"),
//   		OutputSelection: jsii.String("outputSelection"),
//   		ProgramDateTime: jsii.String("programDateTime"),
//   		ProgramDateTimeClock: jsii.String("programDateTimeClock"),
//   		ProgramDateTimePeriod: jsii.Number(123),
//   		RedundantManifest: jsii.String("redundantManifest"),
//   		SegmentationMode: jsii.String("segmentationMode"),
//   		SegmentLength: jsii.Number(123),
//   		SegmentsPerSubdirectory: jsii.Number(123),
//   		StreamInfResolution: jsii.String("streamInfResolution"),
//   		TimedMetadataId3Frame: jsii.String("timedMetadataId3Frame"),
//   		TimedMetadataId3Period: jsii.Number(123),
//   		TimestampDeltaMilliseconds: jsii.Number(123),
//   		TsFileMode: jsii.String("tsFileMode"),
//   	},
//   	MediaConnectRouterGroupSettings: &MediaConnectRouterGroupSettingsProperty{
//   		AvailabilityZones: &[]*string{
//   			jsii.String("availabilityZones"),
//   		},
//   	},
//   	MediaPackageGroupSettings: &MediaPackageGroupSettingsProperty{
//   		Destination: &OutputLocationRefProperty{
//   			DestinationRefId: jsii.String("destinationRefId"),
//   		},
//   		MediapackageV2GroupSettings: &MediaPackageV2GroupSettingsProperty{
//   			AdditionalDestinations: &[]interface{}{
//   				&AdditionalDestinationsProperty{
//   					Destination: &OutputLocationRefProperty{
//   						DestinationRefId: jsii.String("destinationRefId"),
//   					},
//   				},
//   			},
//   			CaptionLanguageMappings: &[]interface{}{
//   				&CaptionLanguageMappingProperty{
//   					CaptionChannel: jsii.Number(123),
//   					LanguageCode: jsii.String("languageCode"),
//   					LanguageDescription: jsii.String("languageDescription"),
//   				},
//   			},
//   			CaptionLanguageSetting: jsii.String("captionLanguageSetting"),
//   			Id3Behavior: jsii.String("id3Behavior"),
//   			KlvBehavior: jsii.String("klvBehavior"),
//   			NielsenId3Behavior: jsii.String("nielsenId3Behavior"),
//   			Scte35Type: jsii.String("scte35Type"),
//   			SegmentLength: jsii.Number(123),
//   			SegmentLengthUnits: jsii.String("segmentLengthUnits"),
//   			TimedMetadataId3Frame: jsii.String("timedMetadataId3Frame"),
//   			TimedMetadataId3Period: jsii.Number(123),
//   			TimedMetadataPassthrough: jsii.String("timedMetadataPassthrough"),
//   			WatermarkingSettings: &MediaPackageV2WatermarkingSettingsProperty{
//   				MediaPackageV2AbWatermarkerIrdetoSettings: &CmafIngestMediaPackageV2AbWatermarkerIrdetoSettingsProperty{
//   					AdditionalDestinationsAlternateDestinations: &[]interface{}{
//   						&OutputLocationRefProperty{
//   							DestinationRefId: jsii.String("destinationRefId"),
//   						},
//   					},
//   					AlternateDestination: &OutputLocationRefProperty{
//   						DestinationRefId: jsii.String("destinationRefId"),
//   					},
//   					CustomProfile: &AbWatermarkingCustomProfileProperty{
//   						EmbeddingFrequency: jsii.Number(123),
//   						SceneCut: jsii.Number(123),
//   						TargetPsnr: jsii.Number(123),
//   					},
//   					License: jsii.String("license"),
//   					OperatorId: jsii.Number(123),
//   					PolyPeriod: jsii.Number(123),
//   					Profile: jsii.String("profile"),
//   					WatermarkIdLength: jsii.String("watermarkIdLength"),
//   				},
//   			},
//   		},
//   	},
//   	MsSmoothGroupSettings: &MsSmoothGroupSettingsProperty{
//   		AcquisitionPointId: jsii.String("acquisitionPointId"),
//   		AudioOnlyTimecodeControl: jsii.String("audioOnlyTimecodeControl"),
//   		CertificateMode: jsii.String("certificateMode"),
//   		ConnectionRetryInterval: jsii.Number(123),
//   		Destination: &OutputLocationRefProperty{
//   			DestinationRefId: jsii.String("destinationRefId"),
//   		},
//   		EventId: jsii.String("eventId"),
//   		EventIdMode: jsii.String("eventIdMode"),
//   		EventStopBehavior: jsii.String("eventStopBehavior"),
//   		FilecacheDuration: jsii.Number(123),
//   		FragmentLength: jsii.Number(123),
//   		InputLossAction: jsii.String("inputLossAction"),
//   		NumRetries: jsii.Number(123),
//   		RestartDelay: jsii.Number(123),
//   		SegmentationMode: jsii.String("segmentationMode"),
//   		SendDelayMs: jsii.Number(123),
//   		SparseTrackType: jsii.String("sparseTrackType"),
//   		StreamManifestBehavior: jsii.String("streamManifestBehavior"),
//   		TimestampOffset: jsii.String("timestampOffset"),
//   		TimestampOffsetMode: jsii.String("timestampOffsetMode"),
//   	},
//   	MultiplexGroupSettings: &MultiplexGroupSettingsProperty{
//   	},
//   	RtmpGroupSettings: &RtmpGroupSettingsProperty{
//   		AdMarkers: &[]*string{
//   			jsii.String("adMarkers"),
//   		},
//   		AuthenticationScheme: jsii.String("authenticationScheme"),
//   		CacheFullBehavior: jsii.String("cacheFullBehavior"),
//   		CacheLength: jsii.Number(123),
//   		CaptionData: jsii.String("captionData"),
//   		IncludeFillerNalUnits: jsii.String("includeFillerNalUnits"),
//   		InputLossAction: jsii.String("inputLossAction"),
//   		RestartDelay: jsii.Number(123),
//   	},
//   	SrtGroupSettings: &SrtGroupSettingsProperty{
//   		InputLossAction: jsii.String("inputLossAction"),
//   	},
//   	UdpGroupSettings: &UdpGroupSettingsProperty{
//   		InputLossAction: jsii.String("inputLossAction"),
//   		TimedMetadataId3Frame: jsii.String("timedMetadataId3Frame"),
//   		TimedMetadataId3Period: jsii.Number(123),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputgroupsettings.html
//
type CfnChannelPropsMixin_OutputGroupSettingsProperty struct {
	// The configuration of an archive output group.
	//
	// The parent of this entity is OutputGroupSettings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputgroupsettings.html#cfn-medialive-channel-outputgroupsettings-archivegroupsettings
	//
	ArchiveGroupSettings interface{} `field:"optional" json:"archiveGroupSettings" yaml:"archiveGroupSettings"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputgroupsettings.html#cfn-medialive-channel-outputgroupsettings-cmafingestgroupsettings
	//
	CmafIngestGroupSettings interface{} `field:"optional" json:"cmafIngestGroupSettings" yaml:"cmafIngestGroupSettings"`
	// The configuration of a frame capture output group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputgroupsettings.html#cfn-medialive-channel-outputgroupsettings-framecapturegroupsettings
	//
	FrameCaptureGroupSettings interface{} `field:"optional" json:"frameCaptureGroupSettings" yaml:"frameCaptureGroupSettings"`
	// The configuration of an HLS output group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputgroupsettings.html#cfn-medialive-channel-outputgroupsettings-hlsgroupsettings
	//
	HlsGroupSettings interface{} `field:"optional" json:"hlsGroupSettings" yaml:"hlsGroupSettings"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputgroupsettings.html#cfn-medialive-channel-outputgroupsettings-mediaconnectroutergroupsettings
	//
	MediaConnectRouterGroupSettings interface{} `field:"optional" json:"mediaConnectRouterGroupSettings" yaml:"mediaConnectRouterGroupSettings"`
	// The configuration of a MediaPackage output group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputgroupsettings.html#cfn-medialive-channel-outputgroupsettings-mediapackagegroupsettings
	//
	MediaPackageGroupSettings interface{} `field:"optional" json:"mediaPackageGroupSettings" yaml:"mediaPackageGroupSettings"`
	// The configuration of a Microsoft Smooth output group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputgroupsettings.html#cfn-medialive-channel-outputgroupsettings-mssmoothgroupsettings
	//
	MsSmoothGroupSettings interface{} `field:"optional" json:"msSmoothGroupSettings" yaml:"msSmoothGroupSettings"`
	// The settings for a Multiplex output group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputgroupsettings.html#cfn-medialive-channel-outputgroupsettings-multiplexgroupsettings
	//
	MultiplexGroupSettings interface{} `field:"optional" json:"multiplexGroupSettings" yaml:"multiplexGroupSettings"`
	// The configuration of an RTMP output group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputgroupsettings.html#cfn-medialive-channel-outputgroupsettings-rtmpgroupsettings
	//
	RtmpGroupSettings interface{} `field:"optional" json:"rtmpGroupSettings" yaml:"rtmpGroupSettings"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputgroupsettings.html#cfn-medialive-channel-outputgroupsettings-srtgroupsettings
	//
	SrtGroupSettings interface{} `field:"optional" json:"srtGroupSettings" yaml:"srtGroupSettings"`
	// The configuration of a UDP output group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-medialive-channel-outputgroupsettings.html#cfn-medialive-channel-outputgroupsettings-udpgroupsettings
	//
	UdpGroupSettings interface{} `field:"optional" json:"udpGroupSettings" yaml:"udpGroupSettings"`
}

