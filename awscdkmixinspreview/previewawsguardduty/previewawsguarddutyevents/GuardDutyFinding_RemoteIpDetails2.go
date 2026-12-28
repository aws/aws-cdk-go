package previewawsguarddutyevents


// Type definition for RemoteIpDetails_2.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const remoteIpDetails2: guardduty_events.GuardDutyFinding.RemoteIpDetails2 = {
//     city: {
//       cityName: ['cityName'],
//     },
//     country: {
//       countryName: ['countryName'],
//     },
//     geoLocation: {
//       lat: ['lat'],
//       lon: ['lon'],
//     },
//     ipAddressV4: ['ipAddressV4'],
//     organization: {
//       asn: ['asn'],
//       asnOrg: ['asnOrg'],
//       isp: ['isp'],
//       org: ['org'],
//     },
//   };
//
// Experimental.
type GuardDutyFinding_RemoteIpDetails2 struct {
	// city property.
	//
	// Specify an array of string values to match this event if the actual value of city is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	City *GuardDutyFinding_City2 `field:"optional" json:"city" yaml:"city"`
	// country property.
	//
	// Specify an array of string values to match this event if the actual value of country is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Country *GuardDutyFinding_Country2 `field:"optional" json:"country" yaml:"country"`
	// geoLocation property.
	//
	// Specify an array of string values to match this event if the actual value of geoLocation is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	GeoLocation *GuardDutyFinding_GeoLocation `field:"optional" json:"geoLocation" yaml:"geoLocation"`
	// ipAddressV4 property.
	//
	// Specify an array of string values to match this event if the actual value of ipAddressV4 is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	IpAddressV4 *[]*string `field:"optional" json:"ipAddressV4" yaml:"ipAddressV4"`
	// organization property.
	//
	// Specify an array of string values to match this event if the actual value of organization is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Organization *GuardDutyFinding_Organization2 `field:"optional" json:"organization" yaml:"organization"`
}

