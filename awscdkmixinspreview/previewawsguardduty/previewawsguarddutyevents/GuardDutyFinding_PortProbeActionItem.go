package previewawsguarddutyevents


// Type definition for PortProbeActionItem.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const portProbeActionItem: guardduty_events.GuardDutyFinding.PortProbeActionItem = {
//     localIpDetails: {
//       ipAddressV4: ['ipAddressV4'],
//     },
//     localPortDetails: {
//       port: ['port'],
//       portName: ['portName'],
//     },
//     remoteIpDetails: {
//       city: {
//         cityName: ['cityName'],
//       },
//       country: {
//         countryName: ['countryName'],
//       },
//       geoLocation: {
//         lat: ['lat'],
//         lon: ['lon'],
//       },
//       ipAddressV4: ['ipAddressV4'],
//       organization: {
//         asn: ['asn'],
//         asnOrg: ['asnOrg'],
//         isp: ['isp'],
//         org: ['org'],
//       },
//     },
//   };
//
// Experimental.
type GuardDutyFinding_PortProbeActionItem struct {
	// localIpDetails property.
	//
	// Specify an array of string values to match this event if the actual value of localIpDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LocalIpDetails *GuardDutyFinding_LocalIpDetails1 `field:"optional" json:"localIpDetails" yaml:"localIpDetails"`
	// localPortDetails property.
	//
	// Specify an array of string values to match this event if the actual value of localPortDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LocalPortDetails *GuardDutyFinding_LocalPortDetails1 `field:"optional" json:"localPortDetails" yaml:"localPortDetails"`
	// remoteIpDetails property.
	//
	// Specify an array of string values to match this event if the actual value of remoteIpDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RemoteIpDetails *GuardDutyFinding_RemoteIpDetails4 `field:"optional" json:"remoteIpDetails" yaml:"remoteIpDetails"`
}

