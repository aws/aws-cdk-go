package previewawskmsevents

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/awsevents"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

// EventBridge event patterns for Key.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as kms_events } from '@aws-cdk/mixins-preview/aws-kms';
//   import { aws_kms as interfaces_kms } from 'aws-cdk-lib/interfaces';
//
//   declare const keyRef: interfaces_kms.IKeyRef;
//   const keyEvents = kms_events.KeyEvents.fromKey(keyRef);
//
// Experimental.
type KeyEvents interface {
	// EventBridge event pattern for Key AWS API Call via CloudTrail.
	// Experimental.
	AwsAPICallViaCloudTrailPattern(options *AWSAPICallViaCloudTrail_AWSAPICallViaCloudTrailProps) *awsevents.EventPattern
	// EventBridge event pattern for Key KMS CMK Deletion.
	// Experimental.
	KmsCMKDeletionPattern(options *KMSCMKDeletion_KMSCMKDeletionProps) *awsevents.EventPattern
	// EventBridge event pattern for Key KMS CMK Rotation.
	// Experimental.
	KmsCMKRotationPattern(options *KMSCMKRotation_KMSCMKRotationProps) *awsevents.EventPattern
	// EventBridge event pattern for Key KMS Imported Key Material Expiration.
	// Experimental.
	KmsImportedKeyMaterialExpirationPattern(options *KMSImportedKeyMaterialExpiration_KMSImportedKeyMaterialExpirationProps) *awsevents.EventPattern
}

// The jsii proxy struct for KeyEvents
type jsiiProxy_KeyEvents struct {
	_ byte // padding
}

// Create KeyEvents from a Key reference.
// Experimental.
func KeyEvents_FromKey(keyRef interfacesawskms.IKeyRef) KeyEvents {
	_init_.Initialize()

	if err := validateKeyEvents_FromKeyParameters(keyRef); err != nil {
		panic(err)
	}
	var returns KeyEvents

	_jsii_.StaticInvoke(
		"@aws-cdk/mixins-preview.aws_kms.events.KeyEvents",
		"fromKey",
		[]interface{}{keyRef},
		&returns,
	)

	return returns
}

func (k *jsiiProxy_KeyEvents) AwsAPICallViaCloudTrailPattern(options *AWSAPICallViaCloudTrail_AWSAPICallViaCloudTrailProps) *awsevents.EventPattern {
	if err := k.validateAwsAPICallViaCloudTrailPatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.Invoke(
		k,
		"awsAPICallViaCloudTrailPattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

func (k *jsiiProxy_KeyEvents) KmsCMKDeletionPattern(options *KMSCMKDeletion_KMSCMKDeletionProps) *awsevents.EventPattern {
	if err := k.validateKmsCMKDeletionPatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.Invoke(
		k,
		"kmsCMKDeletionPattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

func (k *jsiiProxy_KeyEvents) KmsCMKRotationPattern(options *KMSCMKRotation_KMSCMKRotationProps) *awsevents.EventPattern {
	if err := k.validateKmsCMKRotationPatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.Invoke(
		k,
		"kmsCMKRotationPattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

func (k *jsiiProxy_KeyEvents) KmsImportedKeyMaterialExpirationPattern(options *KMSImportedKeyMaterialExpiration_KMSImportedKeyMaterialExpirationProps) *awsevents.EventPattern {
	if err := k.validateKmsImportedKeyMaterialExpirationPatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.Invoke(
		k,
		"kmsImportedKeyMaterialExpirationPattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

