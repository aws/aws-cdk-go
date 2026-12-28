package previewawsguarddutyevents


// Type definition for Action.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const action: guardduty_events.GuardDutyFinding.Action = {
//     actionType: ['actionType'],
//     awsApiCallAction: {
//       affectedResources: {
//         awsCloudTrailTrail: ['awsCloudTrailTrail'],
//         awsEc2Instance: ['awsEc2Instance'],
//         awsS3Bucket: ['awsS3Bucket'],
//       },
//       api: ['api'],
//       callerType: ['callerType'],
//       errorCode: ['errorCode'],
//       remoteAccountDetails: {
//         accountId: ['accountId'],
//         affiliated: ['affiliated'],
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
//       serviceName: ['serviceName'],
//     },
//     dnsRequestAction: {
//       blocked: ['blocked'],
//       domain: ['domain'],
//       protocol: ['protocol'],
//     },
//     kubernetesApiCallAction: {
//       parameters: ['parameters'],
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
//       requestUri: ['requestUri'],
//       sourceIPs: ['sourceIPs'],
//       statusCode: ['statusCode'],
//       userAgent: ['userAgent'],
//       verb: ['verb'],
//     },
//     networkConnectionAction: {
//       blocked: ['blocked'],
//       connectionDirection: ['connectionDirection'],
//       localIpDetails: {
//         ipAddressV4: ['ipAddressV4'],
//       },
//       localPortDetails: {
//         port: ['port'],
//         portName: ['portName'],
//       },
//       protocol: ['protocol'],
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
//       remotePortDetails: {
//         port: ['port'],
//         portName: ['portName'],
//       },
//     },
//     portProbeAction: {
//       blocked: ['blocked'],
//       portProbeDetails: [{
//         localIpDetails: {
//           ipAddressV4: ['ipAddressV4'],
//         },
//         localPortDetails: {
//           port: ['port'],
//           portName: ['portName'],
//         },
//         remoteIpDetails: {
//           city: {
//             cityName: ['cityName'],
//           },
//           country: {
//             countryName: ['countryName'],
//           },
//           geoLocation: {
//             lat: ['lat'],
//             lon: ['lon'],
//           },
//           ipAddressV4: ['ipAddressV4'],
//           organization: {
//             asn: ['asn'],
//             asnOrg: ['asnOrg'],
//             isp: ['isp'],
//             org: ['org'],
//           },
//         },
//       }],
//     },
//   };
//
// Experimental.
type GuardDutyFinding_Action struct {
	// actionType property.
	//
	// Specify an array of string values to match this event if the actual value of actionType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ActionType *[]*string `field:"optional" json:"actionType" yaml:"actionType"`
	// awsApiCallAction property.
	//
	// Specify an array of string values to match this event if the actual value of awsApiCallAction is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AwsApiCallAction *GuardDutyFinding_AwsApiCallAction1 `field:"optional" json:"awsApiCallAction" yaml:"awsApiCallAction"`
	// dnsRequestAction property.
	//
	// Specify an array of string values to match this event if the actual value of dnsRequestAction is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DnsRequestAction *GuardDutyFinding_DnsRequestAction `field:"optional" json:"dnsRequestAction" yaml:"dnsRequestAction"`
	// kubernetesApiCallAction property.
	//
	// Specify an array of string values to match this event if the actual value of kubernetesApiCallAction is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	KubernetesApiCallAction *GuardDutyFinding_KubernetesApiCallAction `field:"optional" json:"kubernetesApiCallAction" yaml:"kubernetesApiCallAction"`
	// networkConnectionAction property.
	//
	// Specify an array of string values to match this event if the actual value of networkConnectionAction is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NetworkConnectionAction *GuardDutyFinding_NetworkConnectionAction `field:"optional" json:"networkConnectionAction" yaml:"networkConnectionAction"`
	// portProbeAction property.
	//
	// Specify an array of string values to match this event if the actual value of portProbeAction is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PortProbeAction *GuardDutyFinding_PortProbeAction `field:"optional" json:"portProbeAction" yaml:"portProbeAction"`
}

