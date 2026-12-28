package previewawsguarddutyevents


// Type definition for PortProbeAction.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const portProbeAction: guardduty_events.GuardDutyFinding.PortProbeAction = {
//     blocked: ['blocked'],
//     portProbeDetails: [{
//       localIpDetails: {
//         ipAddressV4: ['ipAddressV4'],
//       },
//       localPortDetails: {
//         port: ['port'],
//         portName: ['portName'],
//       },
//       remoteIpDetails: {
//         city: {
//           cityName: ['cityName'],
//         },
//         country: {
//           countryName: ['countryName'],
//         },
//         geoLocation: {
//           lat: ['lat'],
//           lon: ['lon'],
//         },
//         ipAddressV4: ['ipAddressV4'],
//         organization: {
//           asn: ['asn'],
//           asnOrg: ['asnOrg'],
//           isp: ['isp'],
//           org: ['org'],
//         },
//       },
//     }],
//   };
//
// Experimental.
type GuardDutyFinding_PortProbeAction struct {
	// blocked property.
	//
	// Specify an array of string values to match this event if the actual value of blocked is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Blocked *[]*string `field:"optional" json:"blocked" yaml:"blocked"`
	// portProbeDetails property.
	//
	// Specify an array of string values to match this event if the actual value of portProbeDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PortProbeDetails *[]*GuardDutyFinding_PortProbeActionItem `field:"optional" json:"portProbeDetails" yaml:"portProbeDetails"`
}

