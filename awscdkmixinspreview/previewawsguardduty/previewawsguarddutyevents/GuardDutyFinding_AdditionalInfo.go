package previewawsguarddutyevents


// Type definition for AdditionalInfo.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//
//   declare const additionalScannedPorts: any;
//   declare const unusual: any;
//   const additionalInfo: guardduty_events.GuardDutyFinding.AdditionalInfo = {
//     additionalScannedPorts: [additionalScannedPorts],
//     anomalies: {
//       anomalousApIs: ['anomalousApIs'],
//     },
//     apiCalls: [{
//       count: ['count'],
//       firstSeen: ['firstSeen'],
//       lastSeen: ['lastSeen'],
//       name: ['name'],
//     }],
//     domain: ['domain'],
//     inBytes: ['inBytes'],
//     localPort: ['localPort'],
//     newPolicy: {
//       allowUsersToChangePassword: ['allowUsersToChangePassword'],
//       hardExpiry: ['hardExpiry'],
//       maxPasswordAge: ['maxPasswordAge'],
//       minimumPasswordLength: ['minimumPasswordLength'],
//       passwordReusePrevention: ['passwordReusePrevention'],
//       requireLowercaseCharacters: ['requireLowercaseCharacters'],
//       requireNumbers: ['requireNumbers'],
//       requireSymbols: ['requireSymbols'],
//       requireUppercaseCharacters: ['requireUppercaseCharacters'],
//     },
//     oldPolicy: {
//       allowUsersToChangePassword: ['allowUsersToChangePassword'],
//       hardExpiry: ['hardExpiry'],
//       maxPasswordAge: ['maxPasswordAge'],
//       minimumPasswordLength: ['minimumPasswordLength'],
//       passwordReusePrevention: ['passwordReusePrevention'],
//       requireLowercaseCharacters: ['requireLowercaseCharacters'],
//       requireNumbers: ['requireNumbers'],
//       requireSymbols: ['requireSymbols'],
//       requireUppercaseCharacters: ['requireUppercaseCharacters'],
//     },
//     outBytes: ['outBytes'],
//     portsScannedSample: [123],
//     profiledBehavior: {
//       frequentProfiledApIsAccountProfiling: ['frequentProfiledApIsAccountProfiling'],
//       frequentProfiledApIsUserIdentityProfiling: ['frequentProfiledApIsUserIdentityProfiling'],
//       frequentProfiledAsNsAccountProfiling: ['frequentProfiledAsNsAccountProfiling'],
//       frequentProfiledAsNsBucketProfiling: ['frequentProfiledAsNsBucketProfiling'],
//       frequentProfiledAsNsUserIdentityProfiling: ['frequentProfiledAsNsUserIdentityProfiling'],
//       frequentProfiledBucketsAccountProfiling: ['frequentProfiledBucketsAccountProfiling'],
//       frequentProfiledBucketsUserIdentityProfiling: ['frequentProfiledBucketsUserIdentityProfiling'],
//       frequentProfiledUserAgentsAccountProfiling: ['frequentProfiledUserAgentsAccountProfiling'],
//       frequentProfiledUserAgentsUserIdentityProfiling: ['frequentProfiledUserAgentsUserIdentityProfiling'],
//       frequentProfiledUserNamesAccountProfiling: ['frequentProfiledUserNamesAccountProfiling'],
//       frequentProfiledUserNamesBucketProfiling: ['frequentProfiledUserNamesBucketProfiling'],
//       frequentProfiledUserTypesAccountProfiling: ['frequentProfiledUserTypesAccountProfiling'],
//       infrequentProfiledApIsAccountProfiling: ['infrequentProfiledApIsAccountProfiling'],
//       infrequentProfiledApIsUserIdentityProfiling: ['infrequentProfiledApIsUserIdentityProfiling'],
//       infrequentProfiledAsNsAccountProfiling: ['infrequentProfiledAsNsAccountProfiling'],
//       infrequentProfiledAsNsBucketProfiling: ['infrequentProfiledAsNsBucketProfiling'],
//       infrequentProfiledAsNsUserIdentityProfiling: ['infrequentProfiledAsNsUserIdentityProfiling'],
//       infrequentProfiledBucketsAccountProfiling: ['infrequentProfiledBucketsAccountProfiling'],
//       infrequentProfiledBucketsUserIdentityProfiling: ['infrequentProfiledBucketsUserIdentityProfiling'],
//       infrequentProfiledUserAgentsAccountProfiling: ['infrequentProfiledUserAgentsAccountProfiling'],
//       infrequentProfiledUserAgentsUserIdentityProfiling: ['infrequentProfiledUserAgentsUserIdentityProfiling'],
//       infrequentProfiledUserNamesAccountProfiling: ['infrequentProfiledUserNamesAccountProfiling'],
//       infrequentProfiledUserNamesBucketProfiling: ['infrequentProfiledUserNamesBucketProfiling'],
//       infrequentProfiledUserTypesAccountProfiling: ['infrequentProfiledUserTypesAccountProfiling'],
//       numberOfHistoricalDailyAvgApIsBucketProfiling: ['numberOfHistoricalDailyAvgApIsBucketProfiling'],
//       numberOfHistoricalDailyAvgApIsBucketUserIdentityProfiling: ['numberOfHistoricalDailyAvgApIsBucketUserIdentityProfiling'],
//       numberOfHistoricalDailyAvgApIsUserIdentityProfiling: ['numberOfHistoricalDailyAvgApIsUserIdentityProfiling'],
//       numberOfHistoricalDailyMaxApIsBucketProfiling: ['numberOfHistoricalDailyMaxApIsBucketProfiling'],
//       numberOfHistoricalDailyMaxApIsBucketUserIdentityProfiling: ['numberOfHistoricalDailyMaxApIsBucketUserIdentityProfiling'],
//       numberOfHistoricalDailyMaxApIsUserIdentityProfiling: ['numberOfHistoricalDailyMaxApIsUserIdentityProfiling'],
//       rareProfiledApIsAccountProfiling: ['rareProfiledApIsAccountProfiling'],
//       rareProfiledApIsUserIdentityProfiling: ['rareProfiledApIsUserIdentityProfiling'],
//       rareProfiledAsNsAccountProfiling: ['rareProfiledAsNsAccountProfiling'],
//       rareProfiledAsNsBucketProfiling: ['rareProfiledAsNsBucketProfiling'],
//       rareProfiledAsNsUserIdentityProfiling: ['rareProfiledAsNsUserIdentityProfiling'],
//       rareProfiledBucketsAccountProfiling: ['rareProfiledBucketsAccountProfiling'],
//       rareProfiledBucketsUserIdentityProfiling: ['rareProfiledBucketsUserIdentityProfiling'],
//       rareProfiledUserAgentsAccountProfiling: ['rareProfiledUserAgentsAccountProfiling'],
//       rareProfiledUserAgentsUserIdentityProfiling: ['rareProfiledUserAgentsUserIdentityProfiling'],
//       rareProfiledUserNamesAccountProfiling: ['rareProfiledUserNamesAccountProfiling'],
//       rareProfiledUserNamesBucketProfiling: ['rareProfiledUserNamesBucketProfiling'],
//       rareProfiledUserTypesAccountProfiling: ['rareProfiledUserTypesAccountProfiling'],
//     },
//     recentCredentials: [{
//       accessKeyId: ['accessKeyId'],
//       ipAddressV4: ['ipAddressV4'],
//       principalId: ['principalId'],
//     }],
//     sample: ['sample'],
//     scannedPort: ['scannedPort'],
//     threatListName: ['threatListName'],
//     threatName: ['threatName'],
//     type: ['type'],
//     unusual: unusual,
//     unusualBehavior: {
//       isUnusualUserIdentity: ['isUnusualUserIdentity'],
//       numberOfPast24HoursApIsBucketProfiling: ['numberOfPast24HoursApIsBucketProfiling'],
//       numberOfPast24HoursApIsBucketUserIdentityProfiling: ['numberOfPast24HoursApIsBucketUserIdentityProfiling'],
//       numberOfPast24HoursApIsUserIdentityProfiling: ['numberOfPast24HoursApIsUserIdentityProfiling'],
//       unusualApIsAccountProfiling: ['unusualApIsAccountProfiling'],
//       unusualApIsUserIdentityProfiling: ['unusualApIsUserIdentityProfiling'],
//       unusualAsNsAccountProfiling: ['unusualAsNsAccountProfiling'],
//       unusualAsNsBucketProfiling: ['unusualAsNsBucketProfiling'],
//       unusualAsNsUserIdentityProfiling: ['unusualAsNsUserIdentityProfiling'],
//       unusualBucketsAccountProfiling: ['unusualBucketsAccountProfiling'],
//       unusualBucketsUserIdentityProfiling: ['unusualBucketsUserIdentityProfiling'],
//       unusualUserAgentsAccountProfiling: ['unusualUserAgentsAccountProfiling'],
//       unusualUserAgentsUserIdentityProfiling: ['unusualUserAgentsUserIdentityProfiling'],
//       unusualUserNamesAccountProfiling: ['unusualUserNamesAccountProfiling'],
//       unusualUserNamesBucketProfiling: ['unusualUserNamesBucketProfiling'],
//       unusualUserTypesAccountProfiling: ['unusualUserTypesAccountProfiling'],
//     },
//     unusualProtocol: ['unusualProtocol'],
//     userAgent: {
//       fullUserAgent: ['fullUserAgent'],
//       userAgentCategory: ['userAgentCategory'],
//     },
//     value: ['value'],
//   };
//
// Experimental.
type GuardDutyFinding_AdditionalInfo struct {
	// additionalScannedPorts property.
	//
	// Specify an array of string values to match this event if the actual value of additionalScannedPorts is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AdditionalScannedPorts *[]interface{} `field:"optional" json:"additionalScannedPorts" yaml:"additionalScannedPorts"`
	// anomalies property.
	//
	// Specify an array of string values to match this event if the actual value of anomalies is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Anomalies *GuardDutyFinding_Anomalies `field:"optional" json:"anomalies" yaml:"anomalies"`
	// apiCalls property.
	//
	// Specify an array of string values to match this event if the actual value of apiCalls is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ApiCalls *[]*GuardDutyFinding_AdditionalInfoItem `field:"optional" json:"apiCalls" yaml:"apiCalls"`
	// domain property.
	//
	// Specify an array of string values to match this event if the actual value of domain is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Domain *[]*string `field:"optional" json:"domain" yaml:"domain"`
	// inBytes property.
	//
	// Specify an array of string values to match this event if the actual value of inBytes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InBytes *[]*string `field:"optional" json:"inBytes" yaml:"inBytes"`
	// localPort property.
	//
	// Specify an array of string values to match this event if the actual value of localPort is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LocalPort *[]*string `field:"optional" json:"localPort" yaml:"localPort"`
	// newPolicy property.
	//
	// Specify an array of string values to match this event if the actual value of newPolicy is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NewPolicy *GuardDutyFinding_NewPolicy `field:"optional" json:"newPolicy" yaml:"newPolicy"`
	// oldPolicy property.
	//
	// Specify an array of string values to match this event if the actual value of oldPolicy is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	OldPolicy *GuardDutyFinding_OldPolicy `field:"optional" json:"oldPolicy" yaml:"oldPolicy"`
	// outBytes property.
	//
	// Specify an array of string values to match this event if the actual value of outBytes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	OutBytes *[]*string `field:"optional" json:"outBytes" yaml:"outBytes"`
	// portsScannedSample property.
	//
	// Specify an array of string values to match this event if the actual value of portsScannedSample is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PortsScannedSample *[]*float64 `field:"optional" json:"portsScannedSample" yaml:"portsScannedSample"`
	// profiledBehavior property.
	//
	// Specify an array of string values to match this event if the actual value of profiledBehavior is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ProfiledBehavior *GuardDutyFinding_ProfiledBehavior `field:"optional" json:"profiledBehavior" yaml:"profiledBehavior"`
	// recentCredentials property.
	//
	// Specify an array of string values to match this event if the actual value of recentCredentials is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RecentCredentials *[]*GuardDutyFinding_AdditionalInfoItem1 `field:"optional" json:"recentCredentials" yaml:"recentCredentials"`
	// sample property.
	//
	// Specify an array of string values to match this event if the actual value of sample is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Sample *[]*string `field:"optional" json:"sample" yaml:"sample"`
	// scannedPort property.
	//
	// Specify an array of string values to match this event if the actual value of scannedPort is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ScannedPort *[]*string `field:"optional" json:"scannedPort" yaml:"scannedPort"`
	// threatListName property.
	//
	// Specify an array of string values to match this event if the actual value of threatListName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ThreatListName *[]*string `field:"optional" json:"threatListName" yaml:"threatListName"`
	// threatName property.
	//
	// Specify an array of string values to match this event if the actual value of threatName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ThreatName *[]*string `field:"optional" json:"threatName" yaml:"threatName"`
	// type property.
	//
	// Specify an array of string values to match this event if the actual value of type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Type *[]*string `field:"optional" json:"type" yaml:"type"`
	// unusual property.
	//
	// Specify an array of string values to match this event if the actual value of unusual is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Unusual interface{} `field:"optional" json:"unusual" yaml:"unusual"`
	// unusualBehavior property.
	//
	// Specify an array of string values to match this event if the actual value of unusualBehavior is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UnusualBehavior *GuardDutyFinding_UnusualBehavior `field:"optional" json:"unusualBehavior" yaml:"unusualBehavior"`
	// unusualProtocol property.
	//
	// Specify an array of string values to match this event if the actual value of unusualProtocol is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UnusualProtocol *[]*string `field:"optional" json:"unusualProtocol" yaml:"unusualProtocol"`
	// userAgent property.
	//
	// Specify an array of string values to match this event if the actual value of userAgent is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserAgent *GuardDutyFinding_UserAgent `field:"optional" json:"userAgent" yaml:"userAgent"`
	// value property.
	//
	// Specify an array of string values to match this event if the actual value of value is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Value *[]*string `field:"optional" json:"value" yaml:"value"`
}

