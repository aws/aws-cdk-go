package awsses

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnMailManagerRelayPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//
//   declare const noAuthentication: any;
//   const cfnMailManagerRelayMixinProps: ses.CfnMailManagerRelayMixinProps = {
//     authentication: {
//       noAuthentication: noAuthentication,
//       secretArn: 'secretArn',
//     },
//     relayName: 'relayName',
//     serverName: 'serverName',
//     serverPort: 123,
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanagerrelay.html
//
type CfnMailManagerRelayMixinProps struct {
	// Authentication for the relay destination server—specify the secretARN where the SMTP credentials are stored.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanagerrelay.html#cfn-ses-mailmanagerrelay-authentication
	//
	Authentication interface{} `field:"optional" json:"authentication" yaml:"authentication"`
	// The unique relay name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanagerrelay.html#cfn-ses-mailmanagerrelay-relayname
	//
	RelayName *string `field:"optional" json:"relayName" yaml:"relayName"`
	// The destination relay server address.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanagerrelay.html#cfn-ses-mailmanagerrelay-servername
	//
	ServerName *string `field:"optional" json:"serverName" yaml:"serverName"`
	// The destination relay server port.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanagerrelay.html#cfn-ses-mailmanagerrelay-serverport
	//
	ServerPort *float64 `field:"optional" json:"serverPort" yaml:"serverPort"`
	// The tags used to organize, track, or control access for the resource.
	//
	// For example, { "tags": {"key1":"value1", "key2":"value2"} }.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanagerrelay.html#cfn-ses-mailmanagerrelay-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

