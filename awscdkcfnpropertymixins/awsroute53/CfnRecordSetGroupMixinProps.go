package awsroute53


// Properties for CfnRecordSetGroupPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53 as route53 } from '@aws-cdk/cfn-property-mixins';
//   const cfnRecordSetGroupMixinProps: route53.CfnRecordSetGroupMixinProps = {
//     comment: 'comment',
//     hostedZoneId: 'hostedZoneId',
//     hostedZoneName: 'hostedZoneName',
//     recordSets: [{
//       aliasTarget: {
//         dnsName: 'dnsName',
//         evaluateTargetHealth: false,
//         hostedZoneId: 'hostedZoneId',
//       },
//       cidrRoutingConfig: {
//         collectionId: 'collectionId',
//         locationName: 'locationName',
//       },
//       failover: 'failover',
//       geoLocation: {
//         continentCode: 'continentCode',
//         countryCode: 'countryCode',
//         subdivisionCode: 'subdivisionCode',
//       },
//       geoProximityLocation: {
//         awsRegion: 'awsRegion',
//         bias: 123,
//         coordinates: {
//           latitude: 'latitude',
//           longitude: 'longitude',
//         },
//         localZoneGroup: 'localZoneGroup',
//       },
//       healthCheckId: 'healthCheckId',
//       hostedZoneId: 'hostedZoneId',
//       hostedZoneName: 'hostedZoneName',
//       multiValueAnswer: false,
//       name: 'name',
//       region: 'region',
//       resourceRecords: ['resourceRecords'],
//       setIdentifier: 'setIdentifier',
//       ttl: 'ttl',
//       type: 'type',
//       weight: 123,
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53-recordsetgroup.html
//
type CfnRecordSetGroupMixinProps struct {
	// *Optional:* Any comments you want to include about a change batch request.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53-recordsetgroup.html#cfn-route53-recordsetgroup-comment
	//
	Comment *string `field:"optional" json:"comment" yaml:"comment"`
	// The ID of the hosted zone that you want to create records in.
	//
	// Specify either `HostedZoneName` or `HostedZoneId` , but not both. If you have multiple hosted zones with the same domain name, you must specify the hosted zone using `HostedZoneId` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53-recordsetgroup.html#cfn-route53-recordsetgroup-hostedzoneid
	//
	HostedZoneId *string `field:"optional" json:"hostedZoneId" yaml:"hostedZoneId"`
	// The name of the hosted zone that you want to create records in.
	//
	// You must include a trailing dot (for example, `www.example.com.` ) as part of the `HostedZoneName` .
	//
	// When you create a stack using an `AWS::Route53::RecordSet` that specifies `HostedZoneName` , AWS CloudFormation attempts to find a hosted zone whose name matches the `HostedZoneName` . If AWS CloudFormation can't find a hosted zone with a matching domain name, or if there is more than one hosted zone with the specified domain name, AWS CloudFormation will not create the stack.
	//
	// Specify either `HostedZoneName` or `HostedZoneId` , but not both. If you have multiple hosted zones with the same domain name, you must specify the hosted zone using `HostedZoneId` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53-recordsetgroup.html#cfn-route53-recordsetgroup-hostedzonename
	//
	HostedZoneName *string `field:"optional" json:"hostedZoneName" yaml:"hostedZoneName"`
	// A complex type that contains one `RecordSet` element for each record that you want to create.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53-recordsetgroup.html#cfn-route53-recordsetgroup-recordsets
	//
	RecordSets interface{} `field:"optional" json:"recordSets" yaml:"recordSets"`
}

